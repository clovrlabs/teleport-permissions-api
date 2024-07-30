package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"time"

	expect "github.com/google/goexpect"
)

type SlackRequest struct {
	Api_app_id            string `json:"api_app_id" xml:"api_app_id" form:"api_app_id"`
	Channel_id            string `json:"channel_id" xml:"channel_id" form:"channel_id"`
	Channel_name          string `json:"channel_name" xml:"channel_name" form:"channel_name"`
	Command               string `json:"command" xml:"command" form:"command"`
	Is_enterprise_install string `json:"is_enterprise_install" xml:"is_enterprise_install" form:"is_enterprise_install"`
	Response_url          string `json:"response_url" xml:"response_url" form:"response_url"`
	Team_domain           string `json:"team_domain" xml:"team_domain" form:"team_domain"`
	Team_id               string `json:"team_id" xml:"team_id" form:"team_id"`
	Text                  string `json:"text" xml:"text" form:"text"`
	Token                 string `json:"token" xml:"token" form:"token"`
	Trigger_id            string `json:"trigger_id" xml:"trigger_id" form:"trigger_id"`
	User_id               string `json:"user_id" xml:"user_id" form:"user_id"`
	User_name             string `json:"user_name" xml:"user_name" form:"user_name"`
}

type QRRequest struct {
	Uri string `params:"uri"`
}

type UserEntry struct {
	User          string `bson:"username"`
	Secret_string []byte `bson:"secret_string"`
}

type UserOperation struct {
	User           string    `bson:"username"`
	BaseGroups     []string  `bson:"baseGroups"`
	ExpirationTime time.Time `bson:"expirationTime"`
	SlackUserId    string    `bson:"userId"`
}

var (
	passRE   = regexp.MustCompile(".*")
	totpRE   = regexp.MustCompile(".*")
	promptRE = regexp.MustCompile(".*")
)

func tshLogin(endpoints string, user string, password string, totp_secret string) {
	timeout := 2 * time.Second

	e, _, err := expect.Spawn(fmt.Sprintf("tsh login --proxy=%s --auth=local --user=%s", endpoints, user), -1)
	if err != nil {
		fmt.Println(err)
	}
	defer e.Close()
	e.Expect(passRE, timeout)
	e.Send(password + "\n")
	e.Expect(totpRE, timeout)
	e.Send(genOTPValue(totp_secret) + "\n")
	time.Sleep(timeout * 2)

}

// Usage: debugPostRequest(string(c.Body()))
// Useful to debug a Post request to see what are we receiving
func debugPostRequest(body string) {
	values, err := url.ParseQuery(body)
	if err != nil {
		return
	}
	obj := map[string]string{}
	for k, v := range values {
		if len(v) > 0 {
			obj[k] = v[0]
		}
	}

	out, err := json.Marshal(obj)
	if err != nil {
		return
	}

	fmt.Println(string(out))
}
