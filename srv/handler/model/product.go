package model

import (
	__ "goodKill/srv/basic/proto"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"type:varchar(20);comment:'用户名'"`
	Mobile   string `gorm:"type:char(11);comment:'手机号'"`
	Password string `gorm:"type:varchar(32);comment:'密码'"`
}

func (u *User) FindUserByUsername(db *gorm.DB, username string) error {
	return db.Debug().Where("username = ?", username).Find(&u).Error
}

func (u *User) Register(db *gorm.DB) error {
	return db.Debug().Create(&u).Error
}

func (u *User) FindUserById(db *gorm.DB, id int64) error {
	return db.Debug().Where("id = ?", id).Find(&u).Error
}

type Product struct {
	gorm.Model
	Name        string  `json:"name"`        // 商品名称
	Images      string  `json:"images"`      // 商品图片
	Description string  `json:"description"` // 商品描述
	Price       float64 `json:"price"`       // 销售价格
	Stock       int     `json:"stock"`       // 库存
	Status      int     `json:"status"`      // 状态: 0-下架, 1-上架
}

func (p *Product) FindProductByName(db *gorm.DB, name string) error {
	return db.Debug().Where("name = ?", name).Find(&p).Error
}

func (p *Product) ProductAdd(db *gorm.DB) error {
	return db.Debug().Create(&p).Error
}

func (p *Product) FindProductById(db *gorm.DB, id int64) error {
	return db.Debug().Where("id = ?", id).Find(&p).Error
}

type Order struct {
	gorm.Model
	OrderSn   string `gorm:"type:varchar(50);comment:'订单号'"`
	UserId    int64  `gorm:"type:int(11);comment:'用户id'"`
	PayType   int64  `gorm:"type:int(11);comment:'支付方式'"` //1支付宝
	AddressId int64  `gorm:"type:int(11);comment:'地址'"`
	Status    int64  `gorm:"type:int(11);comment:'订单状态'"`
}

type OrderItem struct {
	gorm.Model
	OrderId      int64   `gorm:"type:int(11);comment:'订单id'"`
	ProductId    int64   `gorm:"type:int(11);comment:'菜品id'"`
	ProductName  string  `gorm:"type:varchar(50);comment:'菜品名称'"`
	ProductPrice float64 `gorm:"type:decimal(10,2);comment:'菜品单价'"`
	ProductImg   string  `gorm:"type:varchar(50);comment:'菜品图片'"`
	ProductBio   string  `gorm:"type:varchar(50);comment:'菜品详细'"`
	Quantity     int64   `gorm:"type:int(11);comment:'购买数量'"`
}

func (i *OrderItem) OrderItemAdd(db *gorm.DB) error {
	return db.Debug().Create(&i).Error
}

type Address struct {
	gorm.Model
	Name string `gorm:"type:varchar(50);comment:'收货人姓名'"`
	Tel  string `gorm:"type:varchar(11);comment:'手机号'"`
	Info string `gorm:"type:varchar(225);comment:'详细地址'"`
}

type SecKill struct {
	gorm.Model
	UserId    int    `gorm:"type:int;comment:'用户id'"`
	ProductId int    `gorm:"type:int;comment:'商品id'"`
	Times     string `gorm:"type:varchar(50);comment:'秒杀时间'"`
}

func (k *SecKill) FindSecById(db *gorm.DB, id int64, id2 int64) error {
	return db.Debug().Where("user_id = ? and product_id = ?", id, id2).Find(&k).Error
}

func (k *SecKill) SecKillAdd(db *gorm.DB) error {
	return db.Debug().Create(&k).Error
}

func OrderItemDetail(db *gorm.DB, id int64) ([]*__.OrderItemDetail, error) {
	var list []*__.OrderItemDetail
	err := db.Debug().Model(&OrderItem{}).Select("order_items.*").Where("order_items.id = ?", id).Find(&list).Error
	return list, err
}
