package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

const (
	ParcelStatusRegistered = "registered"
	ParcelStatusSent       = "sent"
	ParcelStatusDelivered  = "delivered"
)

type Parcel struct {
	Number    int
	Client    int
	Status    string
	Address   string
	CreatedAt string
}

type ParcelService struct {
	store ParcelStore
}

func NewParcelService(store ParcelStore) ParcelService {
	return ParcelService{store: store}
}

func (s ParcelService) Register(client int, address string) (Parcel, error) {
	parcel := Parcel{
		Client:    client,
		Status:    ParcelStatusRegistered,
		Address:   address,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	id, err := s.store.Add(parcel)
	if err != nil {
		return parcel, err
	}

	parcel.Number = id

	fmt.Printf("New parcel № %d to address %s from client with ID %d registered %s\n",
		parcel.Number, parcel.Address, parcel.Client, parcel.CreatedAt)

	return parcel, nil
}

func (s ParcelService) PrintClientParcels(client int) error {
	parcels, err := s.store.GetByClient(client)
	if err != nil {
		return err
	}

	fmt.Printf("Parcels of client %d:\n", client)
	for _, parcel := range parcels {
		fmt.Printf("Parcel № %d to address %s from client with ID %d registered %s, status %s\n",
			parcel.Number, parcel.Address, parcel.Client, parcel.CreatedAt, parcel.Status)
	}
	fmt.Println()

	return nil
}

func (s ParcelService) NextStatus(number int) error {
	parcel, err := s.store.Get(number)
	if err != nil {
		return err
	}

	var nextStatus string
	switch parcel.Status {
	case ParcelStatusRegistered:
		nextStatus = ParcelStatusSent
	case ParcelStatusSent:
		nextStatus = ParcelStatusDelivered
	case ParcelStatusDelivered:
		return nil
	}

	fmt.Printf("Parcel № %d has new status: %s\n", number, nextStatus)

	return s.store.SetStatus(number, nextStatus)
}

func (s ParcelService) ChangeAddress(number int, address string) error {
	parcel, err := s.store.Get(number)
	if err != nil {
		return err
	}

	if parcel.Status != ParcelStatusRegistered {
		return fmt.Errorf("can not change address of parcel № %d, it has already been sent", number)
	}
	return s.store.SetAddress(number, address)
}

func (s ParcelService) Delete(number int) error {
	parcel, err := s.store.Get(number)
	if err != nil {
		return err
	}

	if parcel.Status != ParcelStatusRegistered {
		return fmt.Errorf("can not delete parcel № %d, it has already been sent", number)
	}
	return s.store.Delete(number)
}

func main() {
	db, err := sql.Open("sqlite", "parcels.db")
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)

	if err := store.Init(); err != nil {
		log.Fatalf("failed to initialize database (create table): %v", err)
	}

	service := NewParcelService(store)
	// registration of a new parcel
	client := 1
	address := "Псков, д. Пушкина, ул. Колотушкина, д. 5"
	p, err := service.Register(client, address)
	if err != nil {
		log.Fatalf("failed to register parcel: %v", err)
	}

	// change of the address of the registered parcel
	newAddress := "Саратов, д. Верхние Зори, ул. Козлова, д. 25"
	err = service.ChangeAddress(p.Number, newAddress)
	if err != nil {
		log.Fatalf("failed to change parcel address: %v", err)
	} else {
		fmt.Printf("Parcel № %d has new address: %s\n", p.Number, newAddress)
	}

	// change of the status of the registered parcel to «sent»
	err = service.NextStatus(p.Number)
	if err != nil {
		log.Fatalf("failed to update parcel status: %v", err)
	}

	err = service.PrintClientParcels(client)
	if err != nil {
		log.Fatalf("failed to print client parcels: %v", err)
	}

	// trying to delete a parcel that has already been sent
	err = service.Delete(p.Number)
	if err != nil {
		fmt.Printf("expected error: %v\n", err)
	} else {
		log.Fatalf("unexpected success: %v", err)
	}

	err = service.PrintClientParcels(client)
	if err != nil {
		log.Fatalf("failed to print client parcels: %v", err)
	}

	// registration of a new parcel
	p, err = service.Register(client, address)
	if err != nil {
		log.Fatalf("failed to register parcel: %v", err)
	}

	// deleting a registered parcel
	err = service.Delete(p.Number)
	if err != nil {
		log.Fatalf("failed to delete parcel: %v", err)
	}

	err = service.PrintClientParcels(client)
	if err != nil {
		log.Fatalf("failed to print client parcels: %v", err)
	}
}
