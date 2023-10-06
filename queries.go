package main

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func checkUserInit(username string, client *mongo.Client, ctx context.Context, database string, col string) bool {
	var filter, option interface{}

	//Query to filter by matching field
	filter = bson.D{{"username", username}}

	//Remove id from results
	option = bson.D{{"_id", 0}}

	//Query to check if the user already has a secret defined
	cursor, err := query(client, ctx, database, col, filter, option)
	// handle the errors.
	if err != nil {
		panic(err)
	}

	var results []bson.D

	// to get bson object  from cursor,
	// returns error if any.
	if err := cursor.All(ctx, &results); err != nil {

		// handle the error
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
	filter = bson.D{{"username", username}}

	//Remove id from results
	option = bson.D{{"_id", 0}}

	//Query to check if the user already has a secret defined
	user, err := queryOneUser(client, ctx, database, col, filter, option)
	// handle the errors.
	if err != nil {
		fmt.Println("Something wrong with mongo query")
		return false
	}
	return testOTPVerify(string(decryptIt(user.Secret_string, enckey)), code)

}

func findUserOperation(username string, client *mongo.Client, ctx context.Context, database string, col string) (user UserOperation, err error) {
	var filter, option interface{}

	//Query to filter by matching field
	filter = bson.D{{"username", username}}

	//Remove id from results
	option = bson.D{{"_id", 0}}

	//Query to check if the user already has a secret defined
	userOperation, err := queryOneUserOperation(client, ctx, database, col, filter, option)
	fmt.Println(userOperation)
	// handle the errors.
	if err != nil {
		fmt.Println("Something wrong with mongo query")
		return userOperation, err
	}
	return userOperation, err

}

func deleteUserOperation(username string, client *mongo.Client, ctx context.Context, database string, col string) (err error) {
	var filter interface{}

	//Query to filter by matching field
	filter = bson.D{{"username", username}}

	//Query to check if the user already has a secret defined
	deletedOperation, err := deleteOne(client, ctx, database, col, filter)
	fmt.Println(deletedOperation)
	// handle the errors.
	if err != nil {
		fmt.Println("Something wrong with mongo query")
		return err
	}
	return err

}
