package container

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/sklinkert/go-ddd/internal/application/services"
	"github.com/sklinkert/go-ddd/internal/config"
	"github.com/sklinkert/go-ddd/internal/domain/repositories"
	"gith
	"github.com/sklinkert/go-ddd/internal/infrastructure/db/postgres"
	"github.com/sklinkert/go-ddd/internal/domain/repositories"
	"github.com/sklinkert/go-ddd/internal/interface/api/rest"
)

type Container struct {
	Config  *config.Config
	DB      *pgx.Conn
	Queries *dbsqlc.Queries

	// Repositories
	IdempotencyRepo repositories.IdempotencyRepository
	MenuRepo        repositories.MenuRepository
	StaffRepo       repositories.StaffRepository
	OrderRepo       repositories.OrderRepository

	// Services
	OrderService *services.OrderService
	MenuService  *services.MenuService
	StaffService *services.StaffService

	// Controllers
	Controllers *rest.Controllers
}

func NewContainer(cfg *config.Config) (*Container, error) {
	c := &Container{Config: cfg}

	if err := c.initDatabase(); err != nil {
		return nil, err
	}

	c.initQueries()
	c.initRepositories()
	c.initServices()
	c.initControllers()

	return c, nil
}

func (c *Container) initDatabase() error {
	ctx := context.Background()
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Config.Database.Host,
		c.Config.Database.Port,
		c.Config.Database.User,
		c.Config.Database.Password,
		c.Config.Database.DBName,
		c.Config.Database.SSLMode,
	)

	var err error
	c.DB, err = postgres.NewConnection(ctx, dsn)
	if err != nil {
		return err
	}

	log.Println("Database connected successfully")
	return nil
}

func (c *Container) initQueries() {
	c.Queries = postgres.NewQueries(c.DB)
	log.Println("SQLC queries initialized")
}

func (c *Container) initRepositories() {
	c.IdempotencyRepo = postgres.NewSqlcIdempotencyRepository(c.Queries)
	c.MenuRepo = postgres.NewSqlcMenuRepository(c.Queries)
	c.StaffRepo = postgres.NewSqlcStaffRepository(c.Queries)
	c.OrderRepo = postgres.NewSqlcOrderRepository(c.Queries)
	log.Println("Repositories initialized")
}

func (c *Container) initServices() {
	c.MenuService = services.NewMenuService(c.MenuRepo, c.IdempotencyRepo)
	c.StaffService = services.NewStaffService(c.StaffRepo, c.IdempotencyRepo)
	c.OrderService = services.NewOrderService(c.OrderRepo, c.MenuRepo, c.StaffRepo, c.IdempotencyRepo)
	log.Println("Services initialized")
}

func (c *Container) initControllers() {
	c.Controllers = &rest.Controllers{
		OrderController: rest.NewOrderController(c.OrderService),
		MenuController:  rest.NewMenuController(c.MenuService),
	}
	log.Println("Controllers initialized")
}

func (c *Container) Close(ctx context.Context) {
	if c.DB != nil {
		c.DB.Close(ctx)
	}
}
