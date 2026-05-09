package testutil

import (
	"fmt"
	"time"

	"github.com/zmskv/order-service/internal/domain/order/entity"
)

func SampleOrder(orderID string) entity.Order {
	return entity.Order{
		OrderUID:          orderID,
		TrackNumber:       fmt.Sprintf("TRACK-%s", orderID),
		Entry:             "WBIL",
		Locale:            "en",
		InternalSignature: "perf-signature",
		CustomerID:        "customer-42",
		DeliveryService:   "meest",
		ShardKey:          "9",
		SmID:              99,
		DateCreated:       time.Date(2024, time.November, 8, 15, 4, 5, 0, time.UTC),
		OofShard:          "1",
		Delivery: entity.Delivery{
			Name:    "Perf Test",
			Phone:   "+7 999 000 00 00",
			Zip:     "101000",
			City:    "Moscow",
			Address: "Red Square, 1",
			Region:  "Moscow",
			Email:   "perf@example.com",
		},
		Payment: entity.Payment{
			Transaction:  orderID,
			RequestID:    "request-1",
			Currency:     "USD",
			Provider:     "wbpay",
			Amount:       1817,
			PaymentDT:    1637907727,
			Bank:         "alpha",
			DeliveryCost: 1500,
			GoodsTotal:   317,
			CustomFee:    0,
		},
		Items: []entity.Item{
			{
				ChrtID:      1001,
				TrackNumber: fmt.Sprintf("TRACK-%s", orderID),
				Price:       453,
				RID:         "rid-1",
				Name:        "Phone Case",
				Sale:        20,
				Size:        "0",
				TotalPrice:  362,
				NmID:        100001,
				Brand:       "WB",
				Status:      202,
			},
			{
				ChrtID:      1002,
				TrackNumber: fmt.Sprintf("TRACK-%s", orderID),
				Price:       999,
				RID:         "rid-2",
				Name:        "Keyboard",
				Sale:        15,
				Size:        "0",
				TotalPrice:  849,
				NmID:        100002,
				Brand:       "Logi",
				Status:      202,
			},
			{
				ChrtID:      1003,
				TrackNumber: fmt.Sprintf("TRACK-%s", orderID),
				Price:       606,
				RID:         "rid-3",
				Name:        "Mouse",
				Sale:        10,
				Size:        "0",
				TotalPrice:  546,
				NmID:        100003,
				Brand:       "Logi",
				Status:      202,
			},
		},
	}
}
