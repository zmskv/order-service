package di

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/zmskv/order-service/internal/domain/order/entity"
	"github.com/zmskv/order-service/internal/infrastructure/repository/postgres"
	"github.com/zmskv/order-service/internal/testutil"
)

type benchmarkOrderService struct {
	order entity.Order
	err   error
}

func (s benchmarkOrderService) GetByID(ctx context.Context, id string) (entity.Order, error) {
	if s.err != nil {
		return entity.Order{}, s.err
	}

	order := s.order
	order.OrderUID = id
	order.TrackNumber = "TRACK-" + id
	order.Payment.Transaction = id

	return order, nil
}

func BenchmarkHTTPServerOrderLookupHit(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	gin.DefaultErrorWriter = io.Discard

	server := InitHTTPServer(
		HTTPConfig{Host: "127.0.0.1", Port: "0"},
		benchmarkOrderService{order: testutil.SampleOrder("benchmark-order")},
		zap.NewNop(),
	)

	req := httptest.NewRequest(http.MethodGet, "/order/benchmark-order", nil)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		server.Handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHTTPServerOrderLookupNotFound(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	gin.DefaultErrorWriter = io.Discard

	server := InitHTTPServer(
		HTTPConfig{Host: "127.0.0.1", Port: "0"},
		benchmarkOrderService{err: postgres.ErrOrderNotFound},
		zap.NewNop(),
	)

	req := httptest.NewRequest(http.MethodGet, "/order/missing-order", nil)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		server.Handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusNotFound {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}

func BenchmarkHTTPServerOrderLookupInternalError(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	gin.DefaultErrorWriter = io.Discard

	server := InitHTTPServer(
		HTTPConfig{Host: "127.0.0.1", Port: "0"},
		benchmarkOrderService{err: errors.New("boom")},
		zap.NewNop(),
	)

	req := httptest.NewRequest(http.MethodGet, "/order/missing-order", nil)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		server.Handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusInternalServerError {
			b.Fatalf("unexpected status: %d", rr.Code)
		}
	}
}
