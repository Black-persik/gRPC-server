package order

import (
	pb "LyceumGo/pkg/api/test"
	"LyceumGo/services/orders/internal/service"
	"context"
	"errors"
)

type Handler struct {
	pb.UnimplementedOrderServiceServer
	orderService service.OrderService
}

func NewHandler(orderService service.OrderService) *Handler {
	return &Handler{
		orderService: orderService,
	}
}

func (h *Handler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	order, err := h.orderService.CreateOrder(ctx, req.Item, req.Quantity)
	if err != nil {
		return nil, err
	}
	return &pb.CreateOrderResponse{
		Id: order.Id,
	}, nil
}

func (h *Handler) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {

	order, err := h.orderService.GetOrder(ctx, req.Id)
	if err != nil {
		return nil, errors.New("GetOrder(): error getting order")
	}

	return &pb.GetOrderResponse{
		Order: &pb.Order{
			Id:       order.Id,
			Item:     order.Item,
			Quantity: order.Quantity,
		},
	}, nil

}

func (h *Handler) UpdateOrder(ctx context.Context, req *pb.UpdateOrderRequest) (*pb.UpdateOrderResponse, error) {
	order, err := h.orderService.UpdateOrder(ctx, req.Id, req.Item, req.Quantity)
	if err != nil {
		return nil, errors.New("UpdateOrder(): error updating order")
	}

	return &pb.UpdateOrderResponse{
		Order: &pb.Order{
			Id:       order.Id,
			Item:     order.Item,
			Quantity: order.Quantity,
		},
	}, nil
}

func (h *Handler) DeleteOrder(ctx context.Context, req *pb.DeleteOrderRequest) (*pb.DeleteOrderResponse, error) {
	err := h.orderService.DeleteOrder(ctx, req.Id)
	if err != nil {
		return nil, errors.New("DeleteOrder(): error deleting order")
	}
	return &pb.DeleteOrderResponse{
		Success: true,
	}, nil
}

func (h *Handler) ListOrders(ctx context.Context, _ *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	orders, err := h.orderService.ListOrders(ctx)
	if err != nil {
		return nil, errors.New("ListOrders(): error listing orders")
	}
	var pbOrders []*pb.Order
	for _, order := range orders {
		pbOrders = append(pbOrders, &pb.Order{
			Id:       order.Id,
			Item:     order.Item,
			Quantity: order.Quantity,
		})
	}
	return &pb.ListOrdersResponse{
		Orders: pbOrders,
	}, nil
}
