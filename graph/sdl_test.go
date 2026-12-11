package graph_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"testing"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"

	"github.com/weeb-vip/key-management-service/graph"
	"github.com/weeb-vip/key-management-service/graph/generated"
)

// testdata/live-dotnet-sdl.graphql is `_service { sdl }` as served by the
// .NET service in production (2026-12-11). The Go service replaces it in the
// federated graph, so the object types it contributes must be identical:
// same types, same fields, same argument and field types and nullability, and
// no extra entities.
func TestServiceSDLMatchesTheDotNetService(t *testing.T) {
	live, err := os.ReadFile("testdata/live-dotnet-sdl.graphql")
	require.NoError(t, err)

	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{Resolvers: &graph.Resolver{}}))
	body, _ := json.Marshal(map[string]string{"query": "{ _service { sdl } }"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	srv.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp struct {
		Data struct {
			Service struct {
				SDL string `json:"sdl"`
			} `json:"_service"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.NotEmpty(t, resp.Data.Service.SDL)

	want := objectTypes(t, string(live))
	require.Equal(t, map[string][]string{
		"Key":      {"@key(id)", "body: String!", "id: String!"},
		"Mutation": {"registerPublicKey (publicKey: String!): Key"},
		"Query":    {"keys: [Key!]!"},
	}, want, "the recorded live SDL")
	assert.Equal(t, want, objectTypes(t, resp.Data.Service.SDL))
	if os.Getenv("PRINT_SDL") != "" {
		t.Log(resp.Data.Service.SDL)
	}
}

// objectTypes renders every object type the SDL defines (federation and
// introspection types aside), with @key, fields, arguments and types.
func objectTypes(t *testing.T, sdl string) map[string][]string {
	t.Helper()
	// The federation directives are declared so the SDL loads on its own.
	prelude := `
		scalar _Any
		scalar _FieldSet
		directive @key(fields: _FieldSet!) repeatable on OBJECT | INTERFACE
		directive @extends on OBJECT | INTERFACE
		directive @external on FIELD_DEFINITION
		directive @requires(fields: _FieldSet!) on FIELD_DEFINITION
		directive @provides(fields: _FieldSet!) on FIELD_DEFINITION
	`
	schema, err := gqlparser.LoadSchema(
		&ast.Source{Name: "prelude", Input: prelude},
		&ast.Source{Name: "sdl", Input: stripFederationDecls(sdl)},
	)
	require.NoError(t, err)

	out := map[string][]string{}
	for name, def := range schema.Types {
		if def.Kind != ast.Object || def.BuiltIn || name[0] == '_' {
			continue
		}
		var fields []string
		for _, d := range def.Directives {
			if d.Name == "key" {
				fields = append(fields, "@key("+d.Arguments.ForName("fields").Value.Raw+")")
			}
		}
		for _, f := range def.Fields {
			if f.Name[0] == '_' {
				continue
			}
			sig := f.Name
			for _, a := range f.Arguments {
				sig += " (" + a.Name + ": " + a.Type.String() + ")"
			}
			fields = append(fields, sig+": "+f.Type.String())
		}
		sort.Strings(fields)
		out[name] = fields
	}

	return out
}

// stripFederationDecls drops any federation declarations the SDL carries
// itself, since the prelude provides them.
func stripFederationDecls(sdl string) string {
	var out bytes.Buffer
	for _, line := range bytes.Split([]byte(sdl), []byte("\n")) {
		trimmed := bytes.TrimSpace(line)
		if bytes.HasPrefix(trimmed, []byte("directive @key")) || bytes.HasPrefix(trimmed, []byte("scalar _")) {
			continue
		}
		out.Write(line)
		out.WriteByte('\n')
	}

	return out.String()
}
