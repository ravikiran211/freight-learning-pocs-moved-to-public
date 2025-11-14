package server

import (
	"context"
	"log"
	"proto_example/config"
	"proto_example/models"
	pb_carrier "proto_example/pb/carrier_proto"
)

type CarrierServer struct {
	pb_carrier.UnimplementedCarrierHistoryServiceServer
}

func (s *CarrierServer) GetCarrierHistory(ctx context.Context, req *pb_carrier.GetCarrierHistoryRequest) (*pb_carrier.GetCarrierHistoryResponse, error) {
	db := config.GetDB()
	var carrier models.Carrier
	err := db.QueryRow("SELECT carrier_id, carrier_name, total_deliveries, total_on_time_deliveries FROM carriers WHERE carrier_id = ?", req.CarrierId).
		Scan(&carrier.Carrier_ID, &carrier.Carrier_Name, &carrier.Total_deliveries, &carrier.Total_On_time_deliveries)
	if err != nil {
		log.Printf("DB query failed: %v", err)
		return nil, err
	}
	return &pb_carrier.GetCarrierHistoryResponse{
		Carrier: &pb_carrier.Carrier{
			CarrierId:             int64(carrier.Carrier_ID),
			CarrierName:           carrier.Carrier_Name,
			TotalDeliveries:       int64(carrier.Total_deliveries),
			TotalOnTimeDeliveries: int64(carrier.Total_On_time_deliveries),
		},
	}, nil
}
