package db_test

import (
	"context"
	"fmt"
	"github.com/Keith1039/foptimize/db"
	"github.com/Keith1039/foptimize/schema"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"log"
	"os"
	"reflect"
	"testing"
	"time"
)

var dbClient db.DatabaseClient

var pool *pgxpool.Pool

func init() {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal(err)
	}
}

func init() {
	var err error
	dbClient, err = db.NewDatabaseClient(os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal(err)
	}
	pool = dbClient.GetConn()
}

func genUser() schema.User {
	sub := gofakeit.UUID()
	return schema.User{
		Sub:                 sub,
		Email:               gofakeit.Email(),
		RelevantAirports:    []string{gofakeit.AirlineAirportIATA()},
		SubscribedCountries: []string{gofakeit.Country()},
		Config:              schema.Config{TravelDuration: "2"},
		Threshold:           gofakeit.Number(0, 100),
	}
}

func genUsersOfSpecificFrequency(subscribed bool, batchType schema.BatchType, amount int) []schema.User {
	var users []schema.User
	for i := 0; i < amount; i++ {
		sub := gofakeit.UUID()
		user := schema.User{
			Sub:                 sub,
			Email:               gofakeit.Email(),
			RelevantAirports:    []string{gofakeit.AirlineAirportIATA()},
			SubscribedCountries: []string{gofakeit.Country()},
			Config:              schema.Config{TravelDuration: "2"},
			EmailConfig:         schema.EmailConfig{Subscribed: subscribed, BatchType: batchType},
			Threshold:           gofakeit.Number(0, 100),
		}
		users = append(users, user)
	}
	return users
}

func genDeal() schema.Deal {
	// get the time dates
	startDate := gofakeit.Date()
	afterDate := startDate.Add(time.Hour * time.Duration(24*gofakeit.Number(14, 21)))
	return schema.Deal{
		DestinationID:        gofakeit.AirlineAirportIATA(),
		Name:                 gofakeit.City(),
		Country:              gofakeit.Country(),
		Price:                gofakeit.Price(500, 4000),
		AveragePrice:         gofakeit.Price(500, 2000),
		DiscountPercentage:   gofakeit.Price(0, 100),
		FlightLink:           gofakeit.URL(),
		SerpApiFlightLink:    gofakeit.URL(),
		Thumbnail:            gofakeit.URL(),
		StartDate:            startDate.String(),
		EndDate:              afterDate.String(),
		DepartureAirportCode: gofakeit.AirlineAirportIATA(),
		ArrivalAirportCode:   gofakeit.AirlineAirportIATA(),
		FlightDuration:       gofakeit.Number(1, 2000),
		Stops:                gofakeit.Number(0, 10),
		Airline:              gofakeit.AirlineAirport(),
		AirlineCode:          "",
		Description:          "",
		Highlights:           "",
	}
}

func genExpiredDeals(user schema.User, amount int) []schema.Deal {
	var deals []schema.Deal
	for i := 0; i < amount; i++ {
		deal := genDeal()
		deal.Country = user.SubscribedCountries[0]
		deal.DepartureAirportCode = user.RelevantAirports[0]
		deal.DiscountPercentage = float64(user.Threshold) + 1
		t, err := time.Parse(time.DateOnly, "1999-01-01")
		if err != nil {
			log.Fatal(err)
		}
		t2 := t.Add(time.Hour * time.Duration(24*gofakeit.Number(14, 21)))
		deal.StartDate = t.String()
		deal.EndDate = t2.String()
		deals = append(deals, deal)
	}
	return deals
}
func genUserAndDeals(ctx context.Context, amount int) (schema.User, []schema.Deal) {
	user := genUser()
	id, err := dbClient.AddUser(ctx, user)
	if err != nil {
		log.Fatal(err)
	}
	user.Id = id
	deals := make([]schema.Deal, 0)
	for i := 0; i < amount; i++ {
		deal := genDeal()
		deal.Country = user.SubscribedCountries[0]
		deal.DepartureAirportCode = user.RelevantAirports[0]
		deal.DiscountPercentage = float64(user.Threshold) + 1
		deals = append(deals, deal)
	}
	res, err := dbClient.SaveDeals(ctx, id, deals)
	if err != nil {
		log.Fatal(err)
	}
	newDeals := res.MetThreshold
	return user, newDeals
}

func genUserAndNonRelatedDeals(ctx context.Context, amount int) (schema.User, []schema.Deal) {
	user := genUser()
	otherUser := genUser()
	id, err := dbClient.AddUser(ctx, user)
	if err != nil {
		log.Fatal(err)
	}
	user.Id = id
	otherId, err := dbClient.AddUser(ctx, otherUser)
	if err != nil {
		log.Fatal(err)
	}
	otherUser.Id = otherId
	deals := make([]schema.Deal, 0)
	for i := 0; i < amount; i++ {
		deal := genDeal()
		deal.Country = otherUser.SubscribedCountries[0]
		deal.DepartureAirportCode = user.RelevantAirports[0]
		deal.DiscountPercentage = float64(otherUser.Threshold) + 1
		deals = append(deals, deal)
	}
	res, err := dbClient.SaveDeals(ctx, otherUser.Id, deals)
	if err != nil {
		log.Fatal(err)
	}
	newDeals := res.MetThreshold
	return user, newDeals
}

func genNonRelatedDealsWithUser(ctx context.Context, user schema.User, amount int) []schema.Deal {
	otherUser := genUser()
	otherId, err := dbClient.AddUser(ctx, otherUser)
	if err != nil {
		log.Fatal(err)
	}
	otherUser.Id = otherId
	deals := make([]schema.Deal, 0)
	for i := 0; i < amount; i++ {
		deal := genDeal()
		deal.Country = otherUser.SubscribedCountries[0]
		deal.DepartureAirportCode = user.RelevantAirports[0]
		deal.DiscountPercentage = float64(otherUser.Threshold) + 1
		deals = append(deals, deal)
	}
	res, err := dbClient.SaveDeals(ctx, otherUser.Id, deals)
	if err != nil {
		log.Fatal(err)
	}
	newDeals := res.MetThreshold
	return newDeals
}

func genNonRelatedDealsForUser(ctx context.Context, user schema.User, amount int) []schema.Deal {
	otherUser := genUser()
	deals := make([]schema.Deal, 0)
	for i := 0; i < amount; i++ {
		deal := genDeal()
		deal.Country = otherUser.SubscribedCountries[0]
		deal.DepartureAirportCode = user.RelevantAirports[0]
		deal.DiscountPercentage = float64(user.Threshold) + 1
		deals = append(deals, deal)
	}
	res, err := dbClient.SaveDeals(ctx, user.Id, deals)
	if err != nil {
		log.Fatal(err)
	}
	newDeals := res.Others
	return newDeals
}

func getCountForTable(tableName string) int {
	query := fmt.Sprintf("SELECT COUNT(*) as total FROM %s", tableName)
	rows, err := pool.Query(context.Background(), query)
	if err != nil {
		log.Fatal(err)
	}
	rows.Next()
	var total int
	err = rows.Scan(&total)
	if err != nil {
		log.Fatal(err)
	}
	return total
}

func deleteAllDeals() {
	ctx := context.Background()
	_, err := pool.Exec(ctx, `DELETE FROM EMAIL_TRACKING`)
	if err != nil {
		log.Fatal(err)
	}
	_, err = pool.Exec(ctx, `DELETE FROM DEAL_MAPPING`)
	if err != nil {
		log.Fatal(err)
	}
	_, err = pool.Exec(ctx, `DELETE FROM DEALS`)
	if err != nil {
		log.Fatal(err)
	}
}

func TestDatabaseClient_AddUser(t *testing.T) {
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	// grab latest user
	query := `SELECT ID, SUB, EMAIL, ACTIVATED,RELEVANT_AIRPORTS, SUBSCRIBED_COUNTRIES, CONFIG, EMAIL_CONFIG, THRESHOLD, CREATED_AT, UPDATED_AT FROM USERS WHERE ID=$1`
	rows, err := pool.Query(ctx, query, id)
	if err != nil {
		t.Fatal(err)
	}
	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[schema.User])
	if err != nil {
		t.Fatal(err)
	}
	// account for any slight difference
	testUser.CreatedAt = user.CreatedAt
	testUser.UpdatedAt = user.UpdatedAt
	if !reflect.DeepEqual(user, testUser) {
		t.Fatalf("user: %+v is not equal to test user: %+v", user, testUser)
	}
}

func TestDatabaseClient_GetUser(t *testing.T) {
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	user, err := dbClient.GetUser(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	// account for any slight difference
	testUser.CreatedAt = user.CreatedAt
	testUser.UpdatedAt = user.UpdatedAt
	if !reflect.DeepEqual(user, testUser) {
		t.Fatalf("user: %+v is not equal to test user: %+v", user, testUser)
	}
}

func TestDatabaseClient_GetUserViaSub(t *testing.T) {
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser, err = dbClient.GetUser(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	sub := testUser.Sub
	user, err := dbClient.GetUserViaSub(ctx, sub)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(user, testUser) {
		t.Fatalf("expected user: %+v \n received user: %+v", user, testUser)
	}
}

func TestDatabaseClient_GetUsers(t *testing.T) {
	userCount := getCountForTable("users")
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	users, err := dbClient.GetUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if (len(users) - userCount) != 1 {
		t.Fatalf("user count difference more than 1 detected. difference = %d", len(users)-userCount)
	}

}

// create a bunch of users of specific frequency's and see if it matches
func TestDatabaseClient_GetUsersOfFrequency(t *testing.T) {
	var err error
	ctx := context.Background()
	amount := 100
	batchType := schema.QUARTERLY
	// will show up
	users := genUsersOfSpecificFrequency(true, batchType, amount)
	for _, user := range users {
		_, err := dbClient.AddUser(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
	}
	// won't show up because not subscribed
	users = genUsersOfSpecificFrequency(false, batchType, amount)
	for _, user := range users {
		_, err = dbClient.AddUser(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
	}
	// won't show up because wrong BatchType
	users = genUsersOfSpecificFrequency(false, schema.MONTHLY, amount)
	for _, user := range users {
		_, err = dbClient.AddUser(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
	}

	users, err = dbClient.GetUsersOfFrequency(ctx, batchType)
	if err != nil {
		t.Fatal(err)
	}

	if len(users) != amount {
		t.Fatalf("expected %d, received %d", amount, len(users))
	}
}

func TestDatabaseClient_UpdateUser(t *testing.T) {
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	// regenerate some fields for update
	testUser.Email = gofakeit.Email()
	testUser.RelevantAirports = []string{gofakeit.AirlineAirportIATA()}
	testUser.SubscribedCountries = []string{gofakeit.Country()}
	testUser.Config = schema.Config{TravelDuration: "1"}
	testUser.Threshold = gofakeit.Number(0, 100)

	err = dbClient.UpdateUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	user, err := dbClient.GetUser(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	// account for any slight difference
	testUser.CreatedAt = user.CreatedAt
	if reflect.DeepEqual(user, testUser) {
		t.Fatalf("user: %+v should not be equal to test user: %+v", user, testUser)
	}
	testUser.UpdatedAt = user.UpdatedAt
	if !reflect.DeepEqual(user, testUser) {
		t.Fatalf("user: %+v is not equal to test user even after updated field is changed: %+v", user, testUser)
	}
}

func TestDatabaseClient_SaveDeals(t *testing.T) {
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	oldDeal := genDeal()
	oldDeal.DiscountPercentage = float64(testUser.Threshold) + 1
	secondDeal := genDeal()
	secondDeal.DiscountPercentage = float64(testUser.Threshold) - 1
	thirdDeal := genDeal()
	thirdDeal.DiscountPercentage = float64(testUser.Threshold)
	// old deal and third deal will be allowed
	thirdDeal.Country = testUser.SubscribedCountries[0]
	oldDeal.Country = testUser.SubscribedCountries[0]
	res, err := dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{oldDeal, secondDeal, thirdDeal})
	if err != nil {
		t.Fatal(err)
	}
	metThreshold := res.MetThreshold
	if len(metThreshold) != 2 {
		t.Fatalf("expected %d, received %d deals that met threshold", 1, len(metThreshold))
	}

	if !metThreshold[0].HasValidId() {
		t.Fatal("deal returned by 'SaveDeals' returned without an Id")
	}
	query := `SELECT COUNT(*) as total FROM DEAL_MAPPING WHERE USER_ID=$1`
	rows, err := pool.Query(ctx, query, testUser.Id)
	if err != nil {
		t.Fatal(err)
	}
	rows.Next()
	var total int
	err = rows.Scan(&total)
	if err != nil {
		log.Fatal(err)
	}
	if total != 2 {
		t.Fatalf("deals: total should be 2, but got %d", total)
	}

	res, err = dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{oldDeal, secondDeal, thirdDeal})
	if err != nil {
		t.Fatal(err)
	}
	metThreshold = res.MetThreshold
	if len(metThreshold) != 0 {
		t.Fatalf("existing deals should not be returned, but got %d", len(metThreshold))
	}

	invalidDeal := genDeal()
	invalidDeal.StartDate = ""
	res, err = dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{invalidDeal})
	if err == nil {
		t.Fatal("invalid deal should have been rejected")
	}
}

func TestDatabaseClient_SaveDeals_Update(t *testing.T) {
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	deal := genDeal()
	deal.Country = testUser.SubscribedCountries[0]
	deal.DiscountPercentage = float64(testUser.Threshold + 1)
	res, err := dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{deal})
	if err != nil {
		t.Fatal(err)
	}
	metThreshold := res.MetThreshold
	dealId := metThreshold[0].Id
	// change the finances
	deal.Price = gofakeit.Float64Range(0, 9000)
	deal.DiscountPercentage = gofakeit.Float64Range(0, 100)
	deal.AveragePrice = gofakeit.Float64Range(0, 100)

	_, err = dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{deal})
	if err != nil {
		t.Fatal(err)
	}
	retrievedDeal, err := dbClient.GetDeal(ctx, dealId)
	if err != nil {
		t.Fatal(err)
	}
	deal.Id = retrievedDeal.Id
	deal.CreatedAt = retrievedDeal.CreatedAt
	if reflect.DeepEqual(deal, retrievedDeal) {
		t.Fatal("deal should not be equal since updated at field is changed 'SaveDeals'")
	}
	deal.UpdatedAt = retrievedDeal.UpdatedAt
	if !reflect.DeepEqual(deal, retrievedDeal) {
		t.Fatal("deal was not updated properly 'SaveDeals'")
	}

}

func TestDatabaseClient_SaveOtherDeals(t *testing.T) {
	ctx := context.Background()
	amount := 100
	testUser := genUser()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	deleteAllDeals() // to make my life easier
	others := genNonRelatedDealsForUser(ctx, testUser, amount)
	if len(others) != amount {
		t.Fatalf("expected %d, received %d", amount, len(others))
	}
	err = dbClient.SaveOtherDeals(ctx, others)
	if err != nil {
		t.Fatal(err)
	}
	tableCount := getCountForTable("DEALS")
	if tableCount != amount {
		t.Fatalf("expected %d, received %d", amount, tableCount)
	}
}

func TestDatabaseClient_DeleteUser(t *testing.T) {
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	beforeTotal := getCountForTable("USERS")
	err = dbClient.DeleteUser(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	afterTotal := getCountForTable("USERS")
	if (beforeTotal - afterTotal) != 1 {
		t.Fatalf("more than 1 deletion occured. beforeTotal: %d, afterTotal: %d", beforeTotal, afterTotal)
	}
}

func TestDatabaseClient_GetUserDeals(t *testing.T) {
	// generate user
	ctx := context.Background()
	dealAmount := 2
	testUser, testDeals := genUserAndDeals(ctx, dealAmount)
	_, err := dbClient.SaveDeals(ctx, testUser.Id, testDeals)
	if err != nil {
		t.Fatal(err)
	}
	deals, err := dbClient.GetUserDeals(ctx, testUser.Id)
	if err != nil {
		t.Fatal(err)
	}
	if len(deals) != dealAmount {
		t.Fatalf("expect %d deal. received %d deals", dealAmount, len(deals))
	}
}

func TestDatabaseClient_GetNonUserDeals(t *testing.T) {
	deleteAllDeals()
	amount := 10
	ctx := context.Background()
	// generate user
	testUser, _ := genUserAndNonRelatedDeals(ctx, amount)
	deals, err := dbClient.GetNonUserDeals(ctx, testUser.Id, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(deals) != amount {
		t.Fatalf("expect %d deal. received %d deals", amount, len(deals))
	}
}

func TestDatabaseClient_GetNonUserDeals_Limit_Offset(t *testing.T) {
	amount := 10
	ctx := context.Background()
	testUser, createdDeals := genUserAndNonRelatedDeals(ctx, amount)
	deals, err := dbClient.GetNonUserDeals(ctx, testUser.Id, 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(deals) != 5 {
		t.Fatalf("expect %d deal. received %d deals", 5, len(deals))
	}

	for i, nonUserDeal := range deals {
		correctedIndex := len(createdDeals) - 1 - i
		retrievedDeal := createdDeals[correctedIndex]
		retrievedDeal.CreatedAt = nonUserDeal.CreatedAt
		retrievedDeal.UpdatedAt = nonUserDeal.UpdatedAt
		if !reflect.DeepEqual(nonUserDeal, retrievedDeal) {
			t.Fatalf("deals at index %d and index %d don't match.\nexpected: %+v \nreceived: %+v", i, correctedIndex, retrievedDeal, nonUserDeal)
		}
	}

	deals, err = dbClient.GetNonUserDeals(ctx, testUser.Id, 5, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(deals) != 5 {
		t.Fatalf("expect %d deal. received %d deals", 5, len(deals))
	}

	for i, nonUserDeal := range deals {
		correctedIndex := len(deals) - 1 - i
		retrievedDeal := createdDeals[correctedIndex]
		retrievedDeal.CreatedAt = nonUserDeal.CreatedAt
		retrievedDeal.UpdatedAt = nonUserDeal.UpdatedAt
		if !reflect.DeepEqual(nonUserDeal, retrievedDeal) {
			t.Fatalf("deals at index %d and %d don't match.\nexpected: %+v \nreceived: %+v", i, correctedIndex, retrievedDeal, nonUserDeal)
		}
	}

}

func TestDatabaseClient_GetNonUserDeals_Country_Limit_Offset(t *testing.T) {
	deleteAllDeals()
	ctx := context.Background()
	amount := 10
	testUser, createdDeals := genUserAndNonRelatedDeals(ctx, amount)
	subscribedCountry := createdDeals[0].Country

	// make other deals cuz why not
	otherCreatedDeals := genNonRelatedDealsWithUser(ctx, testUser, amount*2)
	otherSubscribedCountry := otherCreatedDeals[0].Country

	if subscribedCountry == otherSubscribedCountry {
		t.Fatal("unlucky, re-run this test")
	}

	deals, err := dbClient.GetNonUserDealsForCountry(ctx, testUser.Id, amount*10, 0, subscribedCountry)
	if err != nil {
		t.Fatal(err)
	}
	if len(deals) != amount {
		t.Fatalf("expect %d deals. received %d deals", amount, len(deals))
	}
	for i, nonUserDeal := range deals {
		correctedIndex := len(deals) - 1 - i
		retrievedDeal := createdDeals[correctedIndex]
		retrievedDeal.CreatedAt = nonUserDeal.CreatedAt
		retrievedDeal.UpdatedAt = nonUserDeal.UpdatedAt
		if !reflect.DeepEqual(nonUserDeal, retrievedDeal) {
			t.Fatalf("deals at index %d and %d don't match.\nexpected: %+v \nreceived: %+v", i, correctedIndex, retrievedDeal, nonUserDeal)
		}
	}

}

func TestDatabaseClient_RemoveDealAssociation(t *testing.T) {
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	deal := genDeal()
	deal.Country = testUser.SubscribedCountries[0]
	deal.DiscountPercentage = float64(testUser.Threshold + 1)
	res, err := dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{deal})
	if err != nil {
		t.Fatal(err)
	}
	metThreshold := res.MetThreshold
	dealId := metThreshold[0].Id
	err = dbClient.RemoveDealAssociation(ctx, testUser.Id, dealId)
	if err != nil {
		t.Fatal(err)
	}
	deals, err := dbClient.GetUserDeals(ctx, testUser.Id)
	if err != nil {
		t.Fatal(err)
	}
	if len(deals) != 0 {
		t.Fatalf("deals should have been removed. length of deals: %d", len(deals))
	}

}

// TODO: Make a test case for transactions
func TestDatabaseClient_reactivate_user_deal(t *testing.T) {
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	deal := genDeal()
	deal.Country = testUser.SubscribedCountries[0]
	deal.DiscountPercentage = float64(testUser.Threshold + 1)
	res, err := dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{deal})
	if err != nil {
		t.Fatal(err)
	}
	metThreshold := res.MetThreshold
	dealId := metThreshold[0].Id
	err = dbClient.RemoveDealAssociation(ctx, testUser.Id, dealId)
	if err != nil {
		t.Fatal(err)
	}
	deals, err := dbClient.GetUserDeals(ctx, testUser.Id)
	if err != nil {
		t.Fatal(err)
	}
	if len(deals) != 0 {
		t.Fatalf("deals should have been removed. length of deals: %d", len(deals))
	}
	err = dbClient.MapUserAndDeal(ctx, dbClient.GetConn(), testUser.Id, dealId)
	if err != nil {
		t.Fatal(err)
	}
	deals, err = dbClient.GetUserDeals(ctx, testUser.Id)
	if err != nil {
		t.Fatal(err)
	}
	if len(deals) != 1 {
		t.Fatalf("deal with id %d failed to be reactiviated", dealId)
	}

}

func TestDatabaseClient_GetDeal(t *testing.T) {
	// generate user
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	deal := genDeal()
	deal.Country = testUser.SubscribedCountries[0]
	deal.DiscountPercentage = float64(testUser.Threshold) + 1
	res, err := dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{deal})
	if err != nil {
		t.Fatal(err)
	}
	returnedDeals := res.MetThreshold
	retrievedDeal, err := dbClient.GetDeal(ctx, returnedDeals[0].Id)
	if err != nil {
		t.Fatal(err)
	}
	deal.Id = retrievedDeal.Id
	deal.CreatedAt = retrievedDeal.CreatedAt
	deal.UpdatedAt = retrievedDeal.UpdatedAt
	if !reflect.DeepEqual(deal, retrievedDeal) {
		t.Fatalf("deal '%+v' is not equal to retrieved deal '%+v'", deal, retrievedDeal)
	}

}

func TestDatabaseClient_AddSentEmail(t *testing.T) {
	// generate user
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	deal := genDeal()
	deal.Country = testUser.SubscribedCountries[0]
	deal.DiscountPercentage = float64(testUser.Threshold) + 1
	res, err := dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{deal})
	if err != nil {
		t.Fatal(err)
	}
	returnedDeals := res.MetThreshold
	emailId := gofakeit.UUID()
	err = dbClient.AddSentEmail(ctx, id, emailId, returnedDeals)
	if err != nil {
		t.Fatal(err)
	}
	query := `SELECT COUNT(*) AS TOTAL FROM EMAIL_TRACKING WHERE EMAIL_ID=$1`
	rows, err := pool.Query(ctx, query, emailId)
	if err != nil {
		t.Fatal(err)
	}
	total, err := pgx.CollectOneRow(rows, pgx.RowTo[int])
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Fatalf("should have found one result, but got %d", total)
	}
}

func TestDatabaseClient_GetUnsentEmails(t *testing.T) {
	// generate user
	testUser := genUser()
	ctx := context.Background()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	// first deal will have an email sent
	deal := genDeal()
	deal.Country = testUser.SubscribedCountries[0]
	deal.DiscountPercentage = float64(testUser.Threshold) + 1

	// deal will be linked but will not have an email sent
	deal2 := genDeal()
	deal2.DiscountPercentage = float64(testUser.Threshold) + 1
	deal2.Country = testUser.SubscribedCountries[0]
	// we have to deal with old entries first
	deleteAllDeals()
	res, err := dbClient.SaveDeals(ctx, testUser.Id, []schema.Deal{deal, deal2})
	if err != nil {
		t.Fatal(err)
	}
	thresholdDeals := res.MetThreshold
	newDeal2 := thresholdDeals[1]
	emailId := gofakeit.UUID()
	err = dbClient.AddSentEmail(ctx, id, emailId, thresholdDeals[:1])
	if err != nil {
		t.Fatal(err)
	}
	userDealLinks, err := dbClient.GetUnsentEmails(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(userDealLinks) != 1 {
		t.Fatalf("expected array of size 1, got %d", len(userDealLinks))
	}
	userDealLink := userDealLinks[0]
	if userDealLink.UserId != id && userDealLink.DealId != newDeal2.Id {
		t.Fatalf("expected user id of '%d' and deal id '%d' but received user id of '%d' and deal id of '%d'", id, newDeal2.Id, userDealLink.UserId, userDealLink.DealId)
	}
}

func TestDatabaseClient_DeleteExpiredDeals(t *testing.T) {
	ctx := context.Background()
	deleteAllDeals() // make my life easier
	amount := 100
	testUser := genUser()
	id, err := dbClient.AddUser(ctx, testUser)
	if err != nil {
		t.Fatal(err)
	}
	testUser.Id = id
	deals := genExpiredDeals(testUser, amount)
	results, err := dbClient.SaveDeals(ctx, id, deals) // save them
	if err != nil {
		t.Fatal(err)
	}

	if len(results.MetThreshold) != amount {
		t.Fatalf("expected amount of deals to be %d, got %d", amount, len(results.MetThreshold))
	}
	affected, err := dbClient.DeleteExpiredDeals(ctx, dbClient.GetConn())
	if err != nil {
		t.Fatal(err)
	}
	if affected < int64(amount) {
		t.Fatalf("expected more than %d deals to be affected but only %d were", amount, affected)
	}
}
