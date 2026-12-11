package key

import (
	"context"
	"time"

	metricsLib "github.com/weeb-vip/go-metrics-lib"
	"github.com/weeb-vip/key-management-service/internal/db"
	"github.com/weeb-vip/key-management-service/metrics"
	"gorm.io/gorm"
)

const tableName = "keys"

type KeyRepositoryImpl interface {
	FindKeysCreatedSince(ctx context.Context, since time.Time) ([]*Key, error)
	FindByID(ctx context.Context, id string) (*Key, error)
	Create(ctx context.Context, key *Key) (*Key, error)
	CleanupKeys(ctx context.Context, createdBefore time.Time) error
}

type KeyRepository struct {
	db *db.DB
}

func NewKeyRepository(db *db.DB) KeyRepositoryImpl {
	return &KeyRepository{db: db}
}

// FindKeysCreatedSince returns every key that has not been soft deleted and
// was created at or after since. A zero since returns every such key.
func (k *KeyRepository) FindKeysCreatedSince(ctx context.Context, since time.Time) ([]*Key, error) {
	startTime := time.Now()

	var keys []*Key
	err := keysCreatedSince(k.db.DB.WithContext(ctx), since).Find(&keys).Error
	recordMetric(startTime, metricsLib.DatabaseMetricMethodSelect, err)
	if err != nil {
		return nil, err
	}

	return keys, nil
}

// keysCreatedSince scopes a query to live keys created at or after since. The
// created_at predicate is served by idx_keys_created_at.
func keysCreatedSince(tx *gorm.DB, since time.Time) *gorm.DB {
	tx = tx.Where("deleted_at IS NULL")
	if since.IsZero() {
		return tx
	}

	return tx.Where("created_at >= ?", since)
}

// FindByID returns the key with the given id, or nil when it does not exist.
func (k *KeyRepository) FindByID(ctx context.Context, id string) (*Key, error) {
	startTime := time.Now()

	var key Key
	err := k.db.DB.WithContext(ctx).Where("id = ?", id).First(&key).Error
	if err == gorm.ErrRecordNotFound {
		recordMetric(startTime, metricsLib.DatabaseMetricMethodSelect, nil)
		return nil, nil
	}
	recordMetric(startTime, metricsLib.DatabaseMetricMethodSelect, err)
	if err != nil {
		return nil, err
	}

	return &key, nil
}

func (k *KeyRepository) Create(ctx context.Context, key *Key) (*Key, error) {
	startTime := time.Now()

	err := k.db.DB.WithContext(ctx).Create(key).Error
	recordMetric(startTime, metricsLib.DatabaseMetricMethodInsert, err)
	if err != nil {
		return nil, err
	}

	return key, nil
}

// CleanupKeys removes every key created before createdBefore.
func (k *KeyRepository) CleanupKeys(ctx context.Context, createdBefore time.Time) error {
	startTime := time.Now()

	err := k.db.DB.WithContext(ctx).Where("created_at < ?", createdBefore).Delete(&Key{}).Error
	recordMetric(startTime, metricsLib.DatabaseMetricMethodDelete, err)

	return err
}

func recordMetric(startTime time.Time, method string, err error) {
	result := metrics.Success
	if err != nil {
		result = metrics.Error
	}

	metrics.GetAppMetrics().DatabaseMetric(float64(time.Since(startTime).Milliseconds()), tableName, method, result)
}
