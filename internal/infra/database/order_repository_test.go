package database

import (
	"database/sql"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/paulocseno/clean-architecture/internal/entity"
	"github.com/stretchr/testify/suite"

	// sqlite3
	_ "github.com/mattn/go-sqlite3"
)

type OrderRepositoryTestSuite struct {
	suite.Suite
	Db *sql.DB
}

func (suite *OrderRepositoryTestSuite) SetupSuite() {
	db, err := sql.Open("sqlite3", ":memory:")
	suite.NoError(err)
	db.Exec("CREATE TABLE orders (id varchar(255) NOT NULL, price float NOT NULL, tax float NOT NULL, final_price float NOT NULL, PRIMARY KEY (id))")
	suite.Db = db
}

func (suite *OrderRepositoryTestSuite) TearDownAllSuite() {
	suite.Db.Close()
}

func TestSuite(t *testing.T) {
	suite.Run(t, new(OrderRepositoryTestSuite))
}

func (suite *OrderRepositoryTestSuite) TestGivenAnOrder_WhenSave_ThenShouldSaveOrder() {
	order, err := entity.NewOrder(uuid.NewString(), 10.0, 2.0)
	suite.NoError(err)
	suite.NoError(order.CalculateFinalPrice())
	repo := NewOrderRepository(suite.Db)
	err = repo.Save(order)
	suite.NoError(err)

	var orderResult entity.Order
	err = suite.Db.QueryRow("Select id, price, tax, final_price from orders where id = ?", order.ID).
		Scan(&orderResult.ID, &orderResult.Price, &orderResult.Tax, &orderResult.FinalPrice)

	suite.NoError(err)
	suite.Equal(order.ID, orderResult.ID)
	suite.Equal(order.Price, orderResult.Price)
	suite.Equal(order.Tax, orderResult.Tax)
	suite.Equal(order.FinalPrice, orderResult.FinalPrice)
}

// Teste do método List
func (suite *OrderRepositoryTestSuite) TestGivenOrders_WhenList_ThenShouldReturnOrders() {
	order1, err := entity.NewOrder(uuid.NewString(), 10.0, 2.0)
	suite.NoError(err)
	suite.NoError(order1.CalculateFinalPrice())
	order2, err := entity.NewOrder(uuid.NewString(), 20.0, 4.0)
	suite.NoError(err)
	suite.NoError(order2.CalculateFinalPrice())
	repo := NewOrderRepository(suite.Db)
	suite.NoError(repo.Save(order1))
	suite.NoError(repo.Save(order2))

	orders, err := repo.List()
	suite.NoError(err)

	index1 := slices.IndexFunc(orders, func(o *entity.Order) bool {
		return o.ID == order1.ID
	})

	if index1 == -1 {
		suite.Fail("Order 1 not found in the list")
	} else {
		suite.Equal(order1.ID, orders[index1].ID)
		suite.Equal(order1.Price, orders[index1].Price)
		suite.Equal(order1.Tax, orders[index1].Tax)
		suite.Equal(order1.FinalPrice, orders[index1].FinalPrice)
	}

	index2 := slices.IndexFunc(orders, func(o *entity.Order) bool {
		return o.ID == order2.ID
	})

	if index1 == -1 {
		suite.Fail("Order 2 not found in the list")
	} else {
		suite.Equal(order2.ID, orders[index2].ID)
		suite.Equal(order2.Price, orders[index2].Price)
		suite.Equal(order2.Tax, orders[index2].Tax)
		suite.Equal(order2.FinalPrice, orders[index2].FinalPrice)
	}
}
