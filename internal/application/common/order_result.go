// internal/application/common/order_result.go
package common

import "github.com/sklinkert/go-ddd/internal/domain/entities"

type OrderResult struct {
	Result *entities.Order `json:"result"`
}
