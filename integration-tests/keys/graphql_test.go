//go:build integration

package keys

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/db"
	kmshttp "github.com/weeb-vip/key-management-service/http"
	internaldb "github.com/weeb-vip/key-management-service/internal/db"
)

// routerOrigin is the Origin the in-cluster router sends, which production's
// registerPublicKey rule requires.
const routerOrigin = "http://cosmo-router.weeb.svc.cluster.local"

var keyIDPattern = regexp.MustCompile(`^key_[0-9A-HJKMNP-TV-Z]{26}$`)

type gqlError struct {
	Message    string         `json:"message"`
	Extensions map[string]any `json:"extensions"`
}

type gqlResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []gqlError      `json:"errors"`
}

type key struct {
	ID   string `json:"id"`
	Body string `json:"body"`
}

// fixture is a migrated EF-shaped database with the real router in front of
// it, configured the way production is.
type fixture struct {
	server *httptest.Server
	conn   *sql.DB
	rows   []seededKey
	now    time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	now := time.Now().UTC()
	dbCfg, rows := newEFDatabase(t, now)
	require.NoError(t, db.MigrateUp(dbCfg))

	rules, err := config.LoadSecurityRules([]string{
		"Security__Rules__registerPublicKey__Header=Origin",
		"Security__Rules__registerPublicKey__Value=" + routerOrigin,
	})
	require.NoError(t, err)
	cfg := config.Config{
		AppConfig:      config.AppConfig{APPName: "key-management-service", Version: "test", Env: "test"},
		DBConfig:       dbCfg,
		SecurityConfig: config.SecurityConfig{Rules: rules},
		KeyConfig:      config.KeyConfig{RetentionHours: 168},
	}

	database, err := internaldb.Open(dbCfg)
	require.NoError(t, err)
	t.Cleanup(func() { database.Close() })

	server := httptest.NewServer(kmshttp.SetupServer(context.Background(), cfg, database))
	t.Cleanup(server.Close)

	return &fixture{server: server, conn: openSQL(t, dbCfg), rows: rows, now: now}
}

func (f *fixture) post(t *testing.T, origin, query string, variables map[string]any) gqlResponse {
	t.Helper()
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, f.server.URL+"/graphql", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var out gqlResponse
	require.NoError(t, json.Unmarshal(raw, &out), string(raw))

	return out
}

const registerMutation = `mutation($publicKey: String!) { registerPublicKey(publicKey: $publicKey) { body id } }`

// register calls registerPublicKey the way auth does and returns the key, or
// nil and the errors.
func (f *fixture) register(t *testing.T, origin, publicKey string) (*key, []gqlError) {
	t.Helper()
	resp := f.post(t, origin, registerMutation, map[string]any{"publicKey": publicKey})
	var data struct {
		RegisterPublicKey *key `json:"registerPublicKey"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &data))

	return data.RegisterPublicKey, resp.Errors
}

func (f *fixture) keys(t *testing.T) []key {
	t.Helper()
	// The query gateway-proxy sends.
	resp := f.post(t, "", `{ keys { id body } }`, nil)
	require.Empty(t, resp.Errors)
	var data struct {
		Keys []key `json:"keys"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &data))

	return data.Keys
}

func (f *fixture) storedBody(t *testing.T, id string) (string, bool) {
	t.Helper()
	var body string
	err := f.conn.QueryRow(`SELECT body FROM keys WHERE id = $1`, id).Scan(&body)
	if err == sql.ErrNoRows {
		return "", false
	}
	require.NoError(t, err)

	return body, true
}

func (f *fixture) count(t *testing.T) int {
	t.Helper()
	var n int
	require.NoError(t, f.conn.QueryRow(`SELECT count(*) FROM keys`).Scan(&n))

	return n
}

func ids(keys []key) []string {
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k.ID)
	}
	sort.Strings(out)

	return out
}

func TestProbes(t *testing.T) {
	f := newFixture(t)
	for _, path := range []string{"/livez", "/readyz", "/healthcheck"} {
		resp, err := http.Get(f.server.URL + path)
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode, path)
	}
}

func TestKeys_ServesOnlyLiveKeysInTheRetentionWindow(t *testing.T) {
	f := newFixture(t)

	cutoff := f.now.Add(-168 * time.Hour)
	var want []key
	for _, row := range f.rows {
		if !row.Deleted && !row.CreatedAt.Before(cutoff) {
			want = append(want, key{ID: row.ID, Body: row.Body})
		}
	}
	require.Len(t, want, 50, "fixture: 30 + 20 live keys inside the window")

	got := f.keys(t)
	assert.Equal(t, ids(want), ids(got))
	byID := map[string]string{}
	for _, k := range got {
		byID[k.ID] = k.Body
	}
	for _, k := range want {
		assert.Equal(t, k.Body, byID[k.ID])
	}
}

func TestRegisterPublicKey_RequiresTheRouterOrigin(t *testing.T) {
	f := newFixture(t)
	before := f.count(t)

	for _, origin := range []string{"", "https://weeb.vip", routerOrigin + "/"} {
		created, errs := f.register(t, origin, "rejected")
		assert.Nil(t, created, "origin %q", origin)
		require.Len(t, errs, 1, "origin %q", origin)
		assert.Equal(t, "OPERATION_NOT_PERMITTED", errs[0].Extensions["code"])
	}

	assert.Equal(t, before, f.count(t), "a rejected registration stores nothing")
}

func TestRegisterPublicKey_StoresAndServesTheKey(t *testing.T) {
	f := newFixture(t)
	before := f.count(t)
	body := "-----BEGIN PUBLIC KEY-----\nMCowBQYDK2VwAyEAnew\n-----END PUBLIC KEY-----"

	created, errs := f.register(t, routerOrigin, body)
	require.Empty(t, errs)
	require.NotNil(t, created)
	assert.Regexp(t, keyIDPattern, created.ID)
	assert.Equal(t, body, created.Body)

	stored, found := f.storedBody(t, created.ID)
	require.True(t, found, "the returned id must be committed")
	assert.Equal(t, body, stored)
	assert.Equal(t, before+1, f.count(t))

	var createdAt time.Time
	var deletedAt sql.NullTime
	require.NoError(t, f.conn.QueryRow(`SELECT created_at, deleted_at FROM keys WHERE id = $1`, created.ID).Scan(&createdAt, &deletedAt))
	assert.WithinDuration(t, time.Now(), createdAt, time.Minute)
	assert.False(t, deletedAt.Valid)

	assert.Contains(t, ids(f.keys(t)), created.ID, "a new key is served by keys")

	// Federated entity lookup by the String id.
	resp := f.post(t, "", `query($r: [_Any!]!) { _entities(representations: $r) { ... on Key { id body } } }`,
		map[string]any{"r": []map[string]any{{"__typename": "Key", "id": created.ID}}})
	require.Empty(t, resp.Errors)
	assert.JSONEq(t, fmt.Sprintf(`{"_entities":[{"id":%q,"body":%q}]}`, created.ID, body), string(resp.Data))
}

func TestRegisterPublicKey_ConcurrentRegistrationsAreAllPersisted(t *testing.T) {
	f := newFixture(t)
	before := f.count(t)

	const workers, perWorker = 32, 8
	type result struct {
		key  *key
		errs []gqlError
		body string
	}
	results := make(chan result, workers*perWorker)

	var wg sync.WaitGroup
	start := make(chan struct{})
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				body := fmt.Sprintf("concurrent-%d-%d", w, i)
				created, errs := f.register(t, routerOrigin, body)
				results <- result{key: created, errs: errs, body: body}
			}
		}(w)
	}
	close(start)
	wg.Wait()
	close(results)

	seen := map[string]bool{}
	for r := range results {
		require.Empty(t, r.errs, r.body)
		require.NotNil(t, r.key, r.body)
		assert.Regexp(t, keyIDPattern, r.key.ID)
		assert.False(t, seen[r.key.ID], "duplicate id %s", r.key.ID)
		seen[r.key.ID] = true

		stored, found := f.storedBody(t, r.key.ID)
		assert.True(t, found, "returned id %s was not committed", r.key.ID)
		assert.Equal(t, r.body, stored)
	}

	assert.Len(t, seen, workers*perWorker)
	assert.Equal(t, before+workers*perWorker, f.count(t))

	served := map[string]bool{}
	for _, k := range f.keys(t) {
		served[k.ID] = true
	}
	for id := range seen {
		assert.True(t, served[id], "registered key %s is not served", id)
	}
}

// A registration whose transaction fails, including at COMMIT, must not
// return an id. A deferred constraint trigger raises only when the
// transaction commits, after the INSERT itself has succeeded.
func TestRegisterPublicKey_ReturnsNoIDWhenTheCommitFails(t *testing.T) {
	f := newFixture(t)

	for _, stmt := range []string{
		`CREATE FUNCTION reject_marked_key() RETURNS trigger LANGUAGE plpgsql AS $$
		 BEGIN
		   IF NEW.body = 'fail-at-commit' THEN
		     RAISE EXCEPTION 'commit rejected for test';
		   END IF;
		   RETURN NEW;
		 END $$`,
		`CREATE CONSTRAINT TRIGGER reject_marked_key AFTER INSERT ON keys
		 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION reject_marked_key()`,
	} {
		_, err := f.conn.Exec(stmt)
		require.NoError(t, err)
	}
	before := f.count(t)

	created, errs := f.register(t, routerOrigin, "fail-at-commit")
	assert.Nil(t, created, "no key may be returned when the commit failed")
	require.Len(t, errs, 1)
	assert.Equal(t, "internal server error", errs[0].Message, "database details are not returned to the client")
	assert.Equal(t, "INTERNAL_SERVER_ERROR", errs[0].Extensions["code"])
	assert.Equal(t, before, f.count(t))

	var n int
	require.NoError(t, f.conn.QueryRow(`SELECT count(*) FROM keys WHERE body = 'fail-at-commit'`).Scan(&n))
	assert.Zero(t, n)

	// The service is unaffected for the next registration.
	ok, errs := f.register(t, routerOrigin, "after-failure")
	require.Empty(t, errs)
	require.NotNil(t, ok)
	_, found := f.storedBody(t, ok.ID)
	assert.True(t, found)
}

func TestRegisterPublicKey_ReturnsNoIDWhenTheDatabaseIsGone(t *testing.T) {
	f := newFixture(t)

	// Revoke the table out from under the service: the INSERT itself fails.
	_, err := f.conn.Exec(`ALTER TABLE keys RENAME TO keys_moved`)
	require.NoError(t, err)
	t.Cleanup(func() { f.conn.Exec(`ALTER TABLE keys_moved RENAME TO keys`) })

	created, errs := f.register(t, routerOrigin, "nowhere")
	assert.Nil(t, created)
	require.Len(t, errs, 1)
	assert.Equal(t, "INTERNAL_SERVER_ERROR", errs[0].Extensions["code"])
}
