package generator

import (
	"encoding/json"
	"reflect"
	"shop/internal/app/domain"
	"strings"
	"testing"
)

func TestGenerator_loadProducts(t *testing.T) {
	var wantProducts []domain.Product
	err := json.Unmarshal([]byte(stringStream), &wantProducts)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		want    []domain.Product
		wantErr bool
	}{
		{
			name:    "success",
			want:    wantProducts,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := load(strings.NewReader(stringStream))
			if (err != nil) != tt.wantErr {
				t.Errorf("loadProducts() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("loadProducts() got = %v, want %v", got, tt.want)
			}

			t.Logf("loadProducts() got = %v", got)
		})
	}
}

const stringStream = `
[
  {
    "product_id": "prod_0001",
    "name": "Golden Crunch Cereal",
    "description": "Golden Crunch Cereal with high quality ingredients and rich flavor.",
    "price": {
      "amount": 6.21,
      "currency": "USD"
    },
    "category": "Breakfast",
    "brand": "Golden",
    "stock": {
      "available": 376,
      "reserved": 43
    },
    "sku": "SKU-00001",
    "tags": [
      "breakfast",
      "product",
      "food"
    ],
    "images": [
      {
        "url": "https://example.com/images/prod_0001.jpg",
        "alt": "Golden Crunch Cereal"
      }
    ],
    "specifications": {
      "weight": "808g",
      "dimensions": "26x7x8 cm",
      "shelf_life": "314 days",
      "calories": "241 kcal"
    },
    "created_at": "2025-01-01T10:00:00Z",
    "updated_at": "2026-06-27T07:19:29.922211Z",
    "index": "products",
    "store_id": "store_001"
  },
  {
    "product_id": "prod_0002",
    "name": "BlueBerryCo Dream Muffin",
    "description": "BlueBerryCo Dream Muffin with high quality ingredients and rich flavor.",
    "price": {
      "amount": 10.2,
      "currency": "USD"
    },
    "category": "Bakery",
    "brand": "BlueBerryCo",
    "stock": {
      "available": 473,
      "reserved": 26
    },
    "sku": "SKU-00002",
    "tags": [
      "bakery",
      "product",
      "food"
    ],
    "images": [
      {
        "url": "https://example.com/images/prod_0002.jpg",
        "alt": "BlueBerryCo Dream Muffin"
      }
    ],
    "specifications": {
      "weight": "308g",
      "dimensions": "10x24x2 cm",
      "shelf_life": "357 days",
      "calories": "730 kcal"
    },
    "created_at": "2025-01-01T10:00:00Z",
    "updated_at": "2026-06-27T07:19:29.922232Z",
    "index": "products",
    "store_id": "store_001"
  }
]
`
