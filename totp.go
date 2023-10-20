package main

import (
	"os"
	"strings"
	"time"

	b64 "encoding/base64"

	qrcode "github.com/skip2/go-qrcode"
	"github.com/xlzd/gotp"
)

// Generate the TOTP uri
func generateTOTPWithSecret(randomSecret string, username string) string {
	totp := gotp.NewDefaultTOTP(randomSecret)
	//fmt.Println("current one-time password is:", totp.Now())

	uri := totp.ProvisioningUri(username, os.Getenv("SLACK_APP_NAME"))

	return uri

}

func generateTOTPqrByUri(uri string) string {
	png, err := qrcode.Encode(uri, qrcode.Medium, 256)
	if err != nil {
		return ""
	}
	return b64.StdEncoding.EncodeToString(png)
}

// Generate a TOPT code based on a secret and confirm that it is valid, for testing
func testOTPVerify(randomSecret string, givenTOTP string) bool {
	totp := gotp.NewDefaultTOTP(randomSecret)

	ok := totp.Verify(strings.TrimSpace(givenTOTP), time.Now().Unix())
	return ok

}

// Get TOTP code
func genOTPValue(randomSecret string) string {
	totp := gotp.NewDefaultTOTP(randomSecret)

	return totp.Now()

}
