// internal/application/interfaces/pos_services.go
package interfaces

import (
	"github.com/sklinkert/go-ddd/internal/application/command"
	"github.com/sklinkert/go-ddd/internal/application/common"
	"github.com/sklinkert/go-ddd/internal/application/query"
)

type OrderService interface {
	CreateOrder(cmd *command.CreateOrderCommand) (*common.OrderResult, error)
	AddOrderItem(cmd *command.AddOrderItemCommand) (*common.OrderResult, error)
	ProcessPayment(cmd *command.ProcessPaymentCommand) (*common.OrderResult, error)
	UpdateOrderStatus(cmd *command.UpdateOrderStatusCommand) (*common.OrderResult, error)
	ApplyDiscount(cmd *command.ApplyDiscountCommand) (*common.OrderResult, error)

	FindOrderById(query *query.GetOrderByIdQuery) (*query.OrderQueryResult, error)
	FindOrdersByStatus(query *query.GetOrdersByStatusQuery) (*query.OrderListQueryResult, error)
	GetDailySales(query *query.GetDailySalesQuery) (*query.DailySalesResult, error)
}

type MenuService interface {
	CreateCategory(cmd *command.CreateMenuCategoryCommand) (*common.MenuCategoryResult, error)
	CreateMenuItem(cmd *command.CreateMenuItemCommand) (*common.MenuItemResult, error)
	UpdateMenuItem(cmd *command.UpdateMenuItemCommand) (*common.MenuItemResult, error)

	FindAllCategories() (*query.MenuCategoryListQueryResult, error)
	FindAvailableMenuItems() (*query.MenuItemListQueryResult, error)
	FindMenuItemsByCategory(query *query.GetMenuItemsByCategoryQuery) (*query.MenuItemListQueryResult, error)
}

//type StaffService interface {
//	CreateStaff(cmd *command.CreateStaffCommand) (*common.StaffResult, error)
//	Login(cmd *command.LoginCommand) (*common.LoginResult, error)
//	UpdateStaff(cmd *command.UpdateStaffCommand) (*common.StaffResult, error)
//
//	FindAllStaff() (*query.StaffListQueryResult, error)
//	FindStaffById(query *query.GetStaffByIdQuery) (*query.StaffQueryResult, error)
//}
