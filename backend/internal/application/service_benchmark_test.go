package application

import (
	"context"
	"testing"

	"go.uber.org/zap"

	"github.com/zmskv/order-service/internal/domain/order/entity"
	"github.com/zmskv/order-service/internal/infrastructure/repository/inmemory"
	"github.com/zmskv/order-service/internal/testutil"
)

type staticOrderRepository struct {
	order entity.Order
	err   error
}

func (r staticOrderRepository) Save(ctx context.Context, order entity.Order) error {
	return nil
}

func (r staticOrderRepository) Get(ctx context.Context, orderUID string) (entity.Order, error) {
	if r.err != nil {
		return entity.Order{}, r.err
	}

	order := r.order
	order.OrderUID = orderUID
	order.TrackNumber = "TRACK-" + orderUID
	order.Payment.Transaction = orderUID

	return order, nil
}

func (r staticOrderRepository) GetAll(ctx context.Context) ([]entity.Order, error) {
	return nil, nil
}

type missOnlyCacheRepository struct{}

func (missOnlyCacheRepository) Save(ctx context.Context, order entity.Order) error {
	return nil
}

func (missOnlyCacheRepository) Get(ctx context.Context, orderUID string) (entity.Order, error) {
	return entity.Order{}, inmemory.ErrOrderNotFound
}

func (missOnlyCacheRepository) GetAll(ctx context.Context) ([]entity.Order, error) {
	return nil, nil
}

func BenchmarkOrderServiceGetByIDCacheHit(b *testing.B) {
	b.ReportAllocs()

	cacheRepo, err := inmemory.NewInMemoryRepository(zap.NewNop())
	if err != nil {
		b.Fatalf("create cache repo: %v", err)
	}

	order := testutil.SampleOrder("benchmark-order")
	if err := cacheRepo.Save(context.Background(), order); err != nil {
		b.Fatalf("seed cache: %v", err)
	}

	service := &OrderService{
		repo:         staticOrderRepository{order: order},
		inMemoryRepo: cacheRepo,
		logger:       zap.NewNop(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := service.GetByID(context.Background(), order.OrderUID); err != nil {
			b.Fatalf("GetByID: %v", err)
		}
	}
}

func BenchmarkOrderServiceGetByIDCacheMiss(b *testing.B) {
	b.ReportAllocs()

	order := testutil.SampleOrder("benchmark-order")
	service := &OrderService{
		repo:         staticOrderRepository{order: order},
		inMemoryRepo: missOnlyCacheRepository{},
		logger:       zap.NewNop(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := service.GetByID(context.Background(), order.OrderUID); err != nil {
			b.Fatalf("GetByID: %v", err)
		}
	}
}
