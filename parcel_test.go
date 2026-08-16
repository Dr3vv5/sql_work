package main

import (
	"database/sql"
	"math/rand"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	tempDBName := "test_parcels_temp.db"
	db, err := sql.Open("sqlite", tempDBName)
	require.NoError(t, err, "Failed to open a temporary database for the test.")

	store := NewParcelStore(db)
	err = store.Init()
	require.NoError(t, err, "Failed to create a table in the test database.")

	defer func() {
		db.Close()
		os.Remove(tempDBName)
	}()

	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err, "Error when adding a package to the database: %v", err)
	require.Greater(t, id, 0, "The package ID must be a positive number, but received: %d", id)
	parcel.Number = id

	// get
	fetchedParcel, err := store.Get(id)
	require.NoError(t, err, "Error when receiving the package: %v", err)
	require.Equal(t, parcel.Number, fetchedParcel.Number)
	require.Equal(t, parcel.Address, fetchedParcel.Address)

	// delete
	err = store.Delete(id)
	require.NoError(t, err, "Error when deleting the package: %v", err)
	_, err = store.Get(id)
	require.Error(t, err, "An error was expected when receiving the deleted package, but it didnt happen.")
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	tempDBName := "test_parcels_temp.db"
	db, err := sql.Open("sqlite", tempDBName)
	require.NoError(t, err, "Failed to open a temporary database for the test.")

	store := NewParcelStore(db)
	err = store.Init()
	require.NoError(t, err, "Failed to create a table in the test database.")

	defer func() {
		db.Close()
		os.Remove(tempDBName)
	}()

	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err, "Error while adding a package")
	require.Greater(t, id, 0, "The ID must be > 0.")
	parcel.Number = id

	// set address
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err, "Error while updating the address")

	// check
	updatedParcel, err := store.Get(id)
	require.NoError(t, err, "Error when receiving a package after changing the address")
	require.Equal(t, newAddress, updatedParcel.Address, "The address hasnt been updated.")
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	tempDBName := "test_parcels_temp.db"
	db, err := sql.Open("sqlite", tempDBName)
	require.NoError(t, err, "Failed to open a temporary database for the test.")

	store := NewParcelStore(db)
	err = store.Init()
	require.NoError(t, err, "Failed to create a table in the test database.")

	defer func() {
		db.Close()
		os.Remove(tempDBName)
	}()

	// add
	parcel := getTestParcel()
	id, err := store.Add(parcel)
	require.NoError(t, err, "Error while adding a package")
	require.Greater(t, id, 0, "ID должен быть > 0")
	parcel.Number = id

	// set status 1: registered -> sent
	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err, "Error when changing the status to 'sent'")

	p1, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, p1.Status, "The status should be sent.")

	// set status 2: sent -> delivered
	err = store.SetStatus(id, ParcelStatusDelivered)
	require.NoError(t, err, "Error when changing the status to 'delivered'.")

	p2, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusDelivered, p2.Status, "The status should be 'delivered'.")
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	tempDBName := "test_parcels_temp.db"
	db, err := sql.Open("sqlite", tempDBName)
	require.NoError(t, err, "Failed to open a temporary database for the test.")

	store := NewParcelStore(db)
	err = store.Init()
	require.NoError(t, err, "Failed to create a table in the test database.")

	defer func() {
		db.Close()
		os.Remove(tempDBName)
	}()

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}

	clientID := randRange.Intn(10_000_000)

	parcels[0].Client = clientID
	parcels[1].Client = clientID
	parcels[2].Client = clientID

	parcelMap := make(map[int]Parcel)

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err, "Error while adding the package %d", i)
		require.Greater(t, id, 0, "The package ID must be > 0.")

		parcels[i].Number = id

		parcelMap[id] = parcels[i]
	}

	storedParcels, err := store.GetByClient(clientID)
	require.NoError(t, err, "Error when retrieving the client's package list")

	require.Lenf(t, storedParcels, len(parcels),
		"The number of received packages (%d) does not match the number of added packages (%d)",
		len(storedParcels), len(parcels))

	for _, p := range storedParcels {

		original, ok := parcelMap[p.Number]
		require.True(t, ok, "The package with ID %d was not found in the expected list.", p.Number)

		require.Equal(t, original.Client, p.Client, "Incorrect client")
		require.Equal(t, original.Address, p.Address, "Incorrect address")
		require.Equal(t, original.Status, p.Status, "Incorrect status")
		require.Equal(t, original.CreatedAt, p.CreatedAt, "Incorrect date created at")
	}
}
