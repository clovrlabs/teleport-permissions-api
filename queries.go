package main

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsonrw"
	"go.mongodb.org/mongo-driver/mongo"
)

func checkUserInit(username string, client *mongo.Client, ctx context.Context, database string, col string) bool {
	var filter, option interface{}

	//Query to filter by matching field
	filter = bson.D{{Key: "username", Value: username}}

	//Remove id from results
	option = bson.D{{Key: "_id", Value: 0}}

	//Query to check if the user already has a secret defined
	cursor, err := query(client, ctx, database, col, filter, option)
	// handle the errors.
	if err != nil {
		fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
		panic(err)
	}

	var results []bson.D

	// to get bson object  from cursor,
	// returns error if any.
	if err := cursor.All(ctx, &results); err != nil {

		// handle the error
		fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
		panic(err)
	}

	if len(results) == 1 {
		return true
	}

	return false
}

func verifyUser(username string, code string, enckey string, client *mongo.Client, ctx context.Context, database string, col string) bool {
	var filter, option interface{}

	//Query to filter by matching field
	filter = bson.D{{Key: "username", Value: username}}

	//Remove id from results
	option = bson.D{{Key: "_id", Value: 0}}

	//Query to check if the user already has a secret defined
	user, err := queryOneUser(client, ctx, database, col, filter, option)
	// handle the errors.
	if err != nil {
		fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"Something wrong with mongo query: " + err.Error() + "\"}")
		return false
	}
	return testOTPVerify(string(decryptIt(user.Secret_string, enckey)), code)

}

func findUserOperation(username string, client *mongo.Client, ctx context.Context, database string, col string) (user UserOperation, err error) {
	var filter, option interface{}

	//Query to filter by matching field
	filter = bson.D{{Key: "username", Value: username}}

	//Remove id from results
	option = bson.D{{Key: "_id", Value: 0}}

	//Query to check if the user already has a secret defined
	userOperation, err := queryOneUserOperation(client, ctx, database, col, filter, option)

	// handle the errors.
	if err != nil {
		fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"Something wrong with mongo query or no previous operation found: " + err.Error() + "\"}")
		return userOperation, err
	}
	return userOperation, err

}

func deleteUserOperation(username string, client *mongo.Client, ctx context.Context, database string, col string) (err error) {
	var filter interface{}

	//Query to filter by matching field
	filter = bson.D{{Key: "username", Value: username}}

	//Query to check if the user already has a secret defined
	_, err = deleteOne(client, ctx, database, col, filter)

	// handle the errors.
	if err != nil {
		fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"Something wrong with mongo query: " + err.Error() + "\"}")
		return err
	}
	return err

}

func findOperationByTime(timeSearch time.Time, client *mongo.Client, ctx context.Context, database string, col string) (operations []UserOperation, err error) {
	var filter, option interface{}
	var operation UserOperation
	var results []bson.D

	//Query to filter by matching field
	filter = bson.D{{Key: "expirationTime", Value: bson.D{{Key: "$lt", Value: timeSearch}}}}

	//Remove id from results
	option = bson.D{{Key: "_id", Value: 0}}

	//Query to check if the user already has a secret defined
	cursor, err := query(client, ctx, database, col, filter, option)

	// to get bson object  from cursor,
	// returns error if any.
	if err := cursor.All(ctx, &results); err != nil {

		fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"Something wrong with mongo query: " + err.Error() + "\"}")
		return operations, err
	}
	for _, doc := range results {

		data, err := bson.Marshal(doc)
		if err != nil {
			panic(err)
		}
		decoder, err := bson.NewDecoder(bsonrw.NewBSONDocumentReader(data))
		if err != nil {
			panic(err)
		}

		decoder.Decode(&operation)
		operations = append(operations, operation)

	}

	// handle the errors.
	if err != nil {
		fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"Something wrong with mongo query: " + err.Error() + "\"}")
		return operations, err
	}
	return operations, err

}
