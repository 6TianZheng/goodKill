package service

import (
	"context"
	"errors"
	"goodKill/srv/basic/config"
	__ "goodKill/srv/basic/proto"
	"goodKill/srv/handler/model"
	"goodKill/srv/pkg"
)

type Server struct {
	__.UnimplementedProductServer
}

func (s *Server) Register(_ context.Context, in *__.RegisterReq) (*__.RegisterResp, error) {

	var user model.User

	err := user.FindUserByUsername(config.DB, in.Username)
	if err != nil {
		return nil, errors.New("查询失败")
	}

	if user.ID != 0 {
		return nil, errors.New("用户不存在")
	}

	user = model.User{
		Username: in.Username,
		Mobile:   in.Mobile,
		Password: pkg.Md5(in.Password),
	}

	err = user.Register(config.DB)
	if err != nil {
		return nil, errors.New("注册失败")
	}

	return &__.RegisterResp{
		Msg:  "注册成功",
		Code: 200,
	}, nil
}

func (s *Server) Login(_ context.Context, in *__.LoginReq) (*__.LoginResp, error) {

	var user model.User

	err := user.FindUserByUsername(config.DB, in.Username)
	if err != nil {
		return nil, errors.New("查询失败")
	}

	if user.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	if user.Password != pkg.Md5(in.Password) {
		return nil, errors.New("密码错误,请重新输入")
	}

	return &__.LoginResp{
		Msg:  "登录成功",
		Code: 200,
	}, nil
}

func (s *Server) ProductAdd(_ context.Context, in *__.ProductAddReq) (*__.ProductAddResp, error) {

	var product model.Product

	err := product.FindProductByName(config.DB, in.Name)
	if err != nil {
		return nil, errors.New("查询失败")
	}

	if product.ID != 0 {
		product.Stock = product.Stock + int(in.Stock)
		config.DB.Save(&product)
	}

	product = model.Product{
		Name:        in.Name,
		Images:      in.Images,
		Description: in.Description,
		Price:       float64(in.Price),
		Stock:       int(in.Stock),
		Status:      1,
	}

	err = product.ProductAdd(config.DB)
	if err != nil {
		return nil, errors.New("商品上架失败")
	}

	return &__.ProductAddResp{
		Msg:  "商品上架成功",
		Code: 200,
	}, nil
}

func (s *Server) SecKillAdd(_ context.Context, in *__.SecKillAddReq) (*__.SecKillAddResp, error) {

	var user model.User

	err := user.FindUserById(config.DB, in.UserId)
	if err != nil {
		return nil, errors.New("查询失败")
	}

	if user.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	var product model.Product

	err = product.FindProductById(config.DB, in.ProductId)
	if err != nil {
		return nil, errors.New("查询失败")
	}

	if product.ID == 0 {
		return nil, errors.New("商品不存在")
	}

	var sec model.SecKill

	err = sec.FindSecById(config.DB, in.UserId, in.ProductId)
	if err != nil {
		return nil, errors.New("查询失败")
	}

	if sec.ID != 0 {
		return nil, errors.New("该商品的秒杀活动已存在,请另择其它")
	}

	sec = model.SecKill{
		UserId:    int(in.UserId),
		ProductId: int(in.ProductId),
		Times:     in.Times,
	}

	err = sec.SecKillAdd(config.DB)
	if err != nil {
		return nil, errors.New("秒杀发布失败")
	}

	return &__.SecKillAddResp{
		Msg:  "秒杀发布成功",
		Code: 200,
	}, nil
}

func (s *Server) OrderItemAdd(_ context.Context, in *__.OrderItemAddReq) (*__.OrderItemAddResp, error) {

	OrderSn := pkg.OrderSn()

	var product model.Product

	err := product.FindProductById(config.DB, in.ProductId)
	if err != nil {
		return nil, errors.New("查询失败")
	}

	if product.ID == 0 {
		return nil, errors.New("商品不存在")
	}

	orderItem := model.OrderItem{
		ProductId: in.ProductId,
		Quantity:  in.Quantity,
	}

	total := product.Price * float64(in.Quantity)

	err = orderItem.OrderItemAdd(config.DB)
	if err != nil {
		return nil, errors.New("订单创建失败: " + err.Error())
	}

	product.Stock = product.Stock - int(in.Quantity)

	PayUrl := pkg.AliPay(OrderSn, total)

	return &__.OrderItemAddResp{
		OrderSn: OrderSn,
		PayUrl:  PayUrl,
		Total:   float32(total),
	}, nil
}

func (s *Server) OrderItemDetail(_ context.Context, in *__.OrderItemDetailReq) (*__.OrderItemDetailResp, error) {

	list, err := model.OrderItemDetail(config.DB, in.Id)
	if err != nil {
		return nil, errors.New("查询失败")
	}

	return &__.OrderItemDetailResp{
		Msg:  "查询成功",
		Code: 200,
		List: list,
	}, nil
}
