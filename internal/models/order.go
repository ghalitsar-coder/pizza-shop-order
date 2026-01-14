package models


import "gorm.io/gorm"

var (
	OrderStatuses = []string{"Order Placed", "Preparing", "Baking", "Quality Check", "Ready"}

	PizzaTypes = []string{"Margherita",
		"Pepperoni",
		"Vegetarian",
		"Hawaiian",
		"Bbq Chicken",
		"Meat Lovers",
		"Buffalo Chicken",
		"Supreme",
		"Truffle Mushroom",
		"Four Cheese"}

	PizzaSizes = []string{"Small", "Medium", "Large", "X-Large"}
)

type OrderModel struct {
	DB *gorm.DB
}


type Order struct {
	ID string `"gorm:primaryKey;size:14" json:"id"`
	Status string `gorm:"not null" json:"status"`
	CustomerName string `gorm:"not null" json:"customerName"`
	Address string `gorm:"not null" json:"address"`
	Phone string `gorm:"not null" json:"phone"`
	Items []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type OrderItem struct {
	ID string `gorm:"primaryKey;size:14" json:"id"`
	OrderID string `gorm:"index;size:14;not null" json:"orderId"`
	Size string `gorm:"not null" json:"size"`
	Pizza string `gorm:"not null" json:"pizza"`
	Instructions string `json:"instructions"`

} 


func (o *Order) BeforeCreate(tx *gorm.DB) (err error) {

	if o.ID == "" {
		o.ID = shortid.MustGenerate()
	}
	return nil
} 

func (oi *OrderItem) BeforeCreate(tx *gorm.DB) (err error) {

	if oi.ID == "" {
		oi.ID = shortid.MustGenerate()
	}
	return nil
} 

func (o *OrderModel) CreateOrder(order *Order) error  {
	return o.DB.Create(order).Error

}


func (o *OrderModel) GetOrder(id string) (*Order , error) {
	var order Order
	err := o.DB.Preload("Items").First(&order , "id = ?",id).Error

	return &order , err
}


