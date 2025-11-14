package models

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Carrier struct {
	Carrier_ID               int    `json:"carrier_id"`
	Carrier_Name             string `json:"carrier_name"`
	Total_deliveries         int    `json:"total_deliveries"`
	Total_On_time_deliveries int    `json:"total_on_time_deliveries"`
}
