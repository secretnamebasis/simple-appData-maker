package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/deroproject/derohe/walletapi/xswd"
	"github.com/gorilla/websocket"
)

var app_name = "simple-appData-maker"

func main() {
	myApp := app.NewWithID(app_name + "_" + rand.Text())
	myWindow := myApp.NewWindow(app_name)
	results := container.NewVBox()
	entry := widget.NewEntry()
	entry.SetPlaceHolder("input converted to appData.txt & appData.txt.signed")

	var encoded string
	id_hyperlink := widget.NewHyperlink(encoded, nil)

	results.Add(container.NewHBox(widget.NewLabel("ID:"), id_hyperlink))

	var sig []byte
	sign_hyperlink := widget.NewHyperlink(string(sig), nil)

	results.Add(container.NewHBox(widget.NewLabel("SIG:"), sign_hyperlink))
	entry.OnSubmitted = func(s string) {
		text := ""
		sha := sha256.New()
		sha.Write([]byte(s))

		hash := sha.Sum(nil)
		encoded := hex.EncodeToString(hash)
		text += "ID: " + encoded + "\n"
		id_hyperlink.SetText(encoded)
		id_hyperlink.OnTapped = func() {
			myApp.Clipboard().SetContent(encoded)
			dialog.ShowInformation("copied to clipboard", encoded, myWindow)
		}

		filename := "appData.txt"
		os.WriteFile(filename, []byte(encoded), 0644)
		text += "Saved to: " + filename + "\n"

		sig := signData(encoded)
		text += "SIGNATURE: " + string(sig) + "\n"
		sign_hyperlink.SetText(string(sig))
		sign_hyperlink.OnTapped = func() {
			myApp.Clipboard().SetContent(string(sig))
			message := string(sig)[:34] + "\n[...]\n" + string(sig)[len(string(sig))-34:]
			dialog.ShowInformation("copied to clipboard", message, myWindow)
		}
		filename = "appData.txt.signed"
		text += "Saved to: " + filename + "\n"
		os.WriteFile(filename, sig, 0644)
		dialog.ShowInformation("", "complete:\nappData.txt & appData.txt.signed saved to disk", myWindow)
		fmt.Println(text)
		fmt.Println("done")
	}
	entry.ActionItem = widget.NewButtonWithIcon("create", theme.DocumentCreateIcon(), func() {
		entry.OnSubmitted(entry.Text)
	})
	myWindow.Resize(fyne.NewSize(650, 275))

	set_ws_conn()
	top := entry
	content := container.NewBorder(top, nil, nil, nil, results)
	myWindow.SetContent(content)
	myWindow.ShowAndRun()
}

var conn *websocket.Conn

func set_ws_conn() {
	websocket_endpoint := "ws://127.0.0.1:44326/xswd"
	var err error

	fmt.Printf("Connecting to %s\n", websocket_endpoint)

	dialer := websocket.Dialer{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // allow self-signed certs
	}

	conn, _, err = dialer.Dial(websocket_endpoint, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("WebSocket connected")
	appData := xswd.ApplicationData{}
	signature := `-----BEGIN DERO SIGNED MESSAGE-----
Address: dero1qyvqpdftj8r6005xs20rnflakmwa5pdxg9vcjzdcuywq2t8skqhvwqglt6x0g
C: 93ad8099661f34a162274368c8eb3ed99ff2bdacdeab8f4800a75a69fa6c935
S: 29bf7da6a5ef7c3d23f79acc37bf9c149321d693ada98837a4e761494f4adcff

MTcyNzJhYjk0NjJkMjViMzBhMWMwMjRiNWNiZjdjYjI3YjMyYzI5M2RjNjRhZDJi
YTM5MmYyOTk4ODIwZGVlZg==
-----END DERO SIGNED MESSAGE-----`
	appData.Signature = []byte(signature)
	appData.Name = "simple-appData-maker"
	appData.Description = "Creating application data must be simple and fun! :)"
	appData.Url = "http://localhost:8080"
	appData.Permissions = map[string]xswd.Permission{
		"SignData": xswd.AlwaysAllow, // because that's what this does
	}
	appData.Id = "17272ab9462d25b30a1c024b5cbf7cb27b32c293dc64ad2ba392f2998820deef"
	if err := conn.WriteJSON(appData); err != nil {
		panic(err)
	}
	fmt.Println("Auth handshake sent")

	_, msg, err := conn.ReadMessage()
	if err != nil {
		panic(err)
	}

	var res xswd.AuthorizationResponse
	if err := json.Unmarshal(msg, &res); err != nil {
		panic(err)
	}
	if !res.Accepted {
		panic(errors.New("app not accepted"))
	}
}

func postBytes(b []byte) []byte {

	err := conn.WriteMessage(websocket.TextMessage, b)
	if err != nil {
		panic(err)
	}

	_, msg, err := conn.ReadMessage()
	if err != nil {
		panic(err)
	}
	return msg
}

func signData(input string) []byte {

	// fmt.Println(estimate)
	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      "SignData",
		"method":  "SignData",
		"params":  []byte(input),
	}
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return nil
	}

	var r xswd.RPCResponse
	if err := json.Unmarshal(postBytes(jsonBytes), &r); err != nil {
		return nil
	}

	bytes, err := base64.StdEncoding.DecodeString(r.Result.(map[string]any)["signature"].(string))
	if err != nil {
		return nil
	}

	return bytes
}
