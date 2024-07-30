package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/gravitational/teleport/api/client"
	"github.com/jasonlvhit/gocron"
	"github.com/slack-go/slack"
	"go.mongodb.org/mongo-driver/mongo"
)

func botDemote(slackApi *slack.Client, mongoClient *mongo.Client, ctx context.Context, database string, teleportCtx context.Context, clt *client.Client) error {
	fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"INFO\",\"source\":\"infologs\",\"msg\":\"Running demotion task based on cron configuration\"}")

	operations, err := findOperationByTime(time.Now(), mongoClient, ctx, database, "promoted")

	if err == nil {
		for _, operation := range operations {
			user, err := clt.GetUser(teleportCtx, operation.User, false)
			if err != nil {
				fmt.Println(err)
				return err
			}

			user.SetKubeGroups(operation.BaseGroups)
			_, er := clt.UpdateUser(teleportCtx, user)
			if er != nil {
				fmt.Println(er)
				return er
			}
			_, _, errr := slackApi.PostMessage(
				os.Getenv("SLACK_CHANNEL_ID"),
				slack.MsgOptionText("Auto demotion for "+operation.User+" was succesful", false),
			)
			if errr != nil {
				fmt.Println(errr)
				return errr
			}

			erd := deleteUserOperation(operation.User, mongoClient, ctx, database, "promoted")
			if erd != nil {
				fmt.Println(erd)
				return erd
			}
		}
	}
	return nil
}

func botDemoteAlert(slackApi *slack.Client, mongoClient *mongo.Client, ctx context.Context, database string) error {
	fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"INFO\",\"source\":\"infologs\",\"msg\":\"Checking operations about to expire\"}")
	currentTime := time.Now()
	operations, err := findOperationByTime(currentTime.Add(time.Minute*5), mongoClient, ctx, database, "promoted")
	if err == nil {
		for _, operation := range operations {
			_, _, errr := slackApi.PostMessage(
				operation.SlackUserId,
				slack.MsgOptionText("Your privileges are about to expire! Less than 5 Minutes remaining! Consider to request another promotion or a demotion in case that you don't need the privileges anymore", false),
			)
			if errr != nil {
				fmt.Println(errr)
				return errr
			}
		}
	}
	return nil
}

func runCronJobs(slackApi *slack.Client, mongoClient *mongo.Client, ctx context.Context, database string, teleportCtx context.Context, clt *client.Client) {
	autoDemote := func() { botDemote(slackApi, mongoClient, ctx, database, teleportCtx, clt) }
	gocron.Every(1).Minute().Do(autoDemote)
	demoteAlert := func() { botDemoteAlert(slackApi, mongoClient, ctx, database) }
	gocron.Every(1).Minute().Do(demoteAlert)
	gocron.Start()
}
