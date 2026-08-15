package product

import (
	"go-demo/common"
	"log"
)

// 商品结构体
type Product struct {
	ID    int
	Name  string
	Price float64
	Stock int
}

// 商品
type ProductService struct {
	products []*Product  // 用来存储商品信息的切片
	logger   *log.Logger // 日志记录器
}

// 创建商品服务
func NewProductService() *ProductService {
	return &ProductService{
		products: make([]*Product, 0),
		logger:   common.NewLogger("[PRODUCT]"),
	}
}

// 添加商品
func (ps *ProductService) AddProduct(name string, price float64, stock int) {

	// 构建商品信息
	product := &Product{
		ID:    len(ps.products) + 1,
		Name:  name,
		Price: price,
		Stock: stock,
	}

	// 添加商品
	ps.products = append(ps.products, product)

	// 打印日志
	ps.logger.Printf("商品添加成功: %s, 价格: %.2f, 库存: %d", name, price, stock)
}

// 根据ID查找商品
func (ps *ProductService) FindProductByID(id int) *Product {
	for _, product := range ps.products {
		if product.ID == id {
			return product
		}
	}
	return nil
}
