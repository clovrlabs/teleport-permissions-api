package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	b64 "encoding/base64"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gravitational/teleport/api/client"

	"github.com/slack-go/slack"
	"github.com/xlzd/gotp"
	"go.mongodb.org/mongo-driver/bson"
)

func main() {
	//Start GoFiber
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})
	app.Use(logger.New(logger.Config{
		TimeFormat: time.RFC1123,
		Format:     "{\"time\":\"${time}\",\"level\":\"INFO\",\"source\":\"accesslog\",\"status\":\"${status}\",\"latency\":\"${latency}\",\"origin\":\"${ip}\",\"method\":\"${method}\",\"path\":\"${path}\"}\n",
	}))

	//Start Slack Library
	slackApi := slack.New(os.Getenv("SLACK_BOT_TOKEN"))

	// Start MongoDB connection
	// Get Client, Context, CancelFunc and err from connect method.
	fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"INFO\",\"source\":\"infologs\", \"msg\":\"Connecting to the Mongo Database\"}")
	mongoClient, ctx, cancel, err := connect("mongodb://" + os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASSWORD") + "@" + os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + "/" + os.Getenv("DB_NAME"))
	if err != nil {
		panic(err)
	}

	database := os.Getenv("DB_NAME")

	// Release resource when the main function is returned.
	defer close(mongoClient, ctx, cancel)

	// Ping mongoDB with Ping method
	ping(mongoClient, ctx)
	fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"INFO\",\"source\":\"infologs\",\"msg\":\"Connected to Mongo!\"}")

	// Start Teleport Connection
	// Check if credentials are set in the envvar, else will use default profile that should be already available
	fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"INFO\",\"source\":\"infologs\",\"msg\":\"Connecting to Teleport\"}")
	if os.Getenv("TELEPORT_USER") != "" {
		tshLogin(os.Getenv("TELEPORT_ENDPOINTS"), os.Getenv("TELEPORT_USER"), os.Getenv("TELEPORT_PASSWORD"), os.Getenv("TELEPORT_TOTP"))
	}
	teleportCtx := context.Background()

	//	creds := client.LoadIdentityFile("auth.pem")

	clt, err := client.New(teleportCtx, client.Config{
		Addrs: []string{
			// Teleport Cloud customers should use <tenantname>.teleport.sh
			os.Getenv("TELEPORT_ENDPOINTS"),
		},
		Credentials: []client.Credentials{
			client.LoadProfile("", ""),
		},
		InsecureAddressDiscovery: true,
	})

	if err != nil {
		fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")

	}

	defer clt.Close()
	fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"INFO\",\"source\":\"infologs\",\"msg\":\"Connected to Teleport!\"}")

	//health method
	app.Get("/health", func(c *fiber.Ctx) error {
		//Check Teleport connection
		if _, err := clt.Ping(ctx); err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return fiber.ErrServiceUnavailable

		}

		//Check Mongo connection
		if err := ping(mongoClient, ctx); err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return fiber.ErrServiceUnavailable

		}

		return c.SendString("{\"health\": \"ok\"}")

	})

	//Start the TOTP user initialization
	app.Post("/slack/init", func(c *fiber.Ctx) error {
		var bsonDocument interface{}

		req := new(SlackRequest)

		if err := c.BodyParser(req); err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return err
		}

		//Public Answer
		_, _, err := slackApi.PostMessage(
			os.Getenv("SLACK_CHANNEL_ID"),
			slack.MsgOptionText("MFA setup requested by "+req.User_name+"", false),
		)

		if err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return err
		}

		alreadyInit := checkUserInit(req.User_name, mongoClient, ctx, database, "init_users")

		if !alreadyInit {
			randomSecret := gotp.RandomSecret(16)
			uri := generateTOTPWithSecret(randomSecret, req.User_name)

			bsonDocument = bson.D{
				{Key: "username", Value: req.User_name},
				{Key: "secret_string", Value: encryptIt([]byte(randomSecret), os.Getenv("ENVKEY"))},
			}

			insertOneResult, err := insertOne(mongoClient, ctx, database, "init_users", bsonDocument)

			// handle the error
			if err != nil {
				fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
				return err
			}

			fmt.Println(insertOneResult.InsertedID)

			//Private answer
			return c.SendString("2FA information \nUri: " + uri + " \nTo get the QR code go to: " + c.BaseURL() + "/totp/qr/" + b64.StdEncoding.EncodeToString([]byte(uri)))
		}

		_, _, er := slackApi.PostMessage(
			os.Getenv("SLACK_CHANNEL_ID"),
			slack.MsgOptionText("Init request by "+req.User_name+" failed, this user was already initialized", false),
		)

		if er != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + er.Error() + "\"}")
			return er
		}

		return c.SendString("Seems that your user is already initialized, please contact an Administrator if you haven't the 2FA credentials and need to reset them")

	})

	// Generate the QR code for a given URI
	app.Get("/totp/qr/:uri", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, fiber.MIMETextHTML)

		uriDec, _ := b64.StdEncoding.DecodeString(c.Params("uri"))
		qrcode := generateTOTPqrByUri(string(uriDec))

		return c.SendString("<html><body><img src='data:image/jpeg;charset=utf-8;base64," + qrcode + "'/></body></html>")

	})

	//Check if a given TOTP code is valid for an user in a given moment
	app.Post("/slack/check", func(c *fiber.Ctx) error {
		req := new(SlackRequest)

		if err := c.BodyParser(req); err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return err
		}

		//Public Answer
		_, _, err := slackApi.PostMessage(
			os.Getenv("SLACK_CHANNEL_ID"),
			slack.MsgOptionText("MFA code test requested by "+req.User_name+"", false),
		)

		if err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return err
		}
		validUser := verifyUser(req.User_name, req.Text, os.Getenv("ENVKEY"), mongoClient, ctx, database, "init_users")

		if validUser {
			_, _, err := slackApi.PostMessage(
				os.Getenv("SLACK_CHANNEL_ID"),
				slack.MsgOptionText("TOTP check request by "+req.User_name+", tested succesfully", false),
			)
			if err != nil {
				fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
				return err
			}
			return c.SendString("Your TOTP configuration seems to be valid!")

		}

		_, _, er := slackApi.PostMessage(
			os.Getenv("SLACK_CHANNEL_ID"),
			slack.MsgOptionText("TOTP check request by "+req.User_name+" failed, this user is not initialized or TOTP incorrect", false),
		)

		if er != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + er.Error() + "\"}")
			return er
		}

		return c.SendString("Seems that your user is not initialized or the provided TOTP is incorrect, please run the /init command to do it or contact an Administrator if you cannot init it")

	})

	app.Post("/slack/listroles", func(c *fiber.Ctx) error {
		groups := strings.Split(os.Getenv("GROUPS"), ",")
		var groupsString string
		for index, element := range groups {
			groupsString += fmt.Sprintln("Level ", index+1, " => ", element)
		}

		return c.SendString("List of access levels available: \n" + groupsString)

	})

	app.Post("/slack/promote", func(c *fiber.Ctx) error {
		var bsonDocument, bsonDocumentFilter interface{}
		var accessLevel int
		var baseGroups []string

		req := new(SlackRequest)

		if err := c.BodyParser(req); err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return err
		}

		//Public Answer
		_, _, err := slackApi.PostMessage(
			os.Getenv("SLACK_CHANNEL_ID"),
			slack.MsgOptionText("Promotion requested by "+req.User_name, false),
		)

		if err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return err
		}

		input := strings.Fields(req.Text)

		validUser := verifyUser(req.User_name, input[0], os.Getenv("ENVKEY"), mongoClient, ctx, database, "init_users")

		if validUser {
			user, err := clt.GetUser(teleportCtx, req.User_name, false)
			if err != nil {
				fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
				return err
			}

			existingOp, err := findUserOperation(req.User_name, mongoClient, ctx, database, "promoted")

			if err != nil {
				baseGroups = user.GetKubeGroups()
			} else {
				baseGroups = existingOp.BaseGroups
			}

			currentTime := time.Now()

			bsonDocument = bson.D{
				{Key: "$set", Value: bson.D{
					{Key: "username", Value: req.User_name},
					{Key: "baseGroups", Value: baseGroups},
					{Key: "expirationTime", Value: currentTime.Add(time.Hour * 1)},
					{Key: "userId", Value: req.User_id},
				}},
			}

			bsonDocumentFilter = bson.D{
				{Key: "username", Value: req.User_name},
			}

			_, er := upsertOne(mongoClient, ctx, database, "promoted", bsonDocument, bsonDocumentFilter)

			// handle the error
			if er != nil {
				fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + er.Error() + "\"}")
				return er
			}

			additionalGroups := strings.Split(os.Getenv("GROUPS"), ",")

			if len(input) > 1 {

				accessLevel, err = strconv.Atoi(input[1])
				if accessLevel == 0 { //Name introduced instead of level
					for k, v := range additionalGroups {
						if v == input[1] {
							accessLevel = k + 1
						}
					}

					if accessLevel == 0 {
						_, _, errr := slackApi.PostMessage(
							os.Getenv("SLACK_CHANNEL_ID"),
							slack.MsgOptionText("Promotion for "+req.User_name+" was not executed, non existing level requested", false),
						)

						if errr != nil {
							fmt.Println(errr)
							return errr
						}
						return c.SendString("The introduced permissions group (" + input[1] + ") doesn't exist")
					}

				} else {
					if accessLevel > len(additionalGroups) {
						if err != nil {
							fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
							return err
						}
						accessLevel = len(additionalGroups)
					}
				}

				if accessLevel <= 0 {
					accessLevel = 1
				}
			} else {
				accessLevel = 1
			}
			accessLevel--

			newGroups := append(baseGroups, additionalGroups[accessLevel])

			user.SetKubeGroups(newGroups)
			_, er = clt.UpdateUser(teleportCtx, user)

			if er != nil {
				fmt.Println(er)
				return er
			}
			_, _, errr := slackApi.PostMessage(
				os.Getenv("SLACK_CHANNEL_ID"),
				slack.MsgOptionText("Promotion for "+req.User_name+" was succesful, level granted: "+additionalGroups[accessLevel], false),
			)

			if errr != nil {
				fmt.Println(errr)
				return errr
			}
			return c.SendString("Your User has been promoted correctly to " + additionalGroups[accessLevel] + " group")

		}

		_, _, er := slackApi.PostMessage(
			os.Getenv("SLACK_CHANNEL_ID"),
			slack.MsgOptionText("Promotion for "+req.User_name+" was not succesful, reason: Incorrect TOTP or User not valid", false),
		)

		if er != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + er.Error() + "\"}")
			return er
		}

		return c.SendString("Seems that your user is not initialized or the provided TOTP is incorrect, please run the /init command to do it or contact an Administrator if you cannot init it")

	})

	app.Post("/slack/demote", func(c *fiber.Ctx) error {
		req := new(SlackRequest)

		if err := c.BodyParser(req); err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return err
		}

		//Public Answer
		_, _, err := slackApi.PostMessage(
			os.Getenv("SLACK_CHANNEL_ID"),
			slack.MsgOptionText("Demote requested by "+req.User_name, false),
		)

		if err != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
			return err
		}

		validUser, err := findUserOperation(req.User_name, mongoClient, ctx, database, "promoted")

		if err == nil {
			user, err := clt.GetUser(teleportCtx, req.User_name, false)
			if err != nil {
				fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + err.Error() + "\"}")
				return err
			}

			user.SetKubeGroups(validUser.BaseGroups)
			_, er := clt.UpdateUser(teleportCtx, user)
			if er != nil {
				fmt.Println(er)
				return er
			}
			_, _, errr := slackApi.PostMessage(
				os.Getenv("SLACK_CHANNEL_ID"),
				slack.MsgOptionText("Demotion for "+req.User_name+" was succesful", false),
			)

			if errr != nil {
				fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + errr.Error() + "\"}")
				return errr
			}

			erd := deleteUserOperation(req.User_name, mongoClient, ctx, database, "promoted")
			if erd != nil {
				fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + erd.Error() + "\"}")
				return erd
			}
			return c.SendString("Your User has been demoted correctly!")

		}

		_, _, er := slackApi.PostMessage(
			os.Getenv("SLACK_CHANNEL_ID"),
			slack.MsgOptionText("Seems that there is no pending operation over "+req.User_name, false),
		)

		if er != nil {
			fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"ERROR\",\"source\":\"infologs\",\"msg\":\"" + er.Error() + "\"}")
			return er
		}

		return c.SendString("Seems that there is no pending operation over your user")

	})
	fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"INFO\",\"source\":\"infologs\",\"msg\":\"Creating background jobs\"}")
	runCronJobs(slackApi, mongoClient, ctx, database, teleportCtx, clt)
	fmt.Println("{\"time\":\"" + time.Now().Format(time.RFC1123) + "\",\"level\":\"INFO\",\"source\":\"infologs\",\"msg\":\"Starting server on port 3000\"}")
	app.Listen(":3000")
}
