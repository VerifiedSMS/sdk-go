# VerifiedSMS Go SDK

## Installation

```bash
go get github.com/VerifiedSMS/sdk-go
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/verifiedsms/verifiedsms-go"
)

func main() {
    client := verifiedsms.NewClient("YOUR_API_KEY")

    // Send SMS
    result, err := client.Send("98XXXXXXXX", "Your OTP is 123456", nil)
    if err != nil {
        panic(err)
    }
    fmt.Println("Message ID:", result.MessageID)

    // Check status
    status, err := client.Status(result.MessageID)
    if err != nil {
        panic(err)
    }
    fmt.Println("Delivery:", status.DeliveryStatus)
}
```

## Configuration

```go
client := verifiedsms.NewClient("YOUR_API_KEY",
    verifiedsms.WithBaseURL("https://your-testing-server.com/api/v2"),
    verifiedsms.WithTimeout(30),
)
```

## Methods

### `Send(destination, message, options)`

```go
result, err := client.Send("98XXXXXXXX,97798YYYYYYYY", "Hello!", &verifiedsms.SendOptions{
    Type:      1,  // 1=Normal, 2=Unicode
    Sensitive: true,
})

// result.MessageID   string
// result.SMSCount    int
// result.Cost        string
// result.NewBalance  string
```

### `Status(messageID)`

```go
status, err := client.Status("a1b2c3d4-e5f6-7890-abcd-ef1234567890")

// status.MessageID       string
// status.Destination     string
// status.Message         string (empty if sensitive)
// status.Status          string
// status.DeliveryStatus  string
// status.Cost            string
// status.CreatedAt       string
// status.AcceptedAt      string
// status.DeliveredAt     string
```

### `Balance()`

```go
balance, err := client.Balance()
fmt.Println(balance.Balance) // "100.00"
```

### `History(options)`

```go
history, err := client.History(&verifiedsms.HistoryOptions{
    Page:     1,
    Limit:    25,
    Status:   "sent",
    DateFrom: "2026-06-01",
    DateTo:   "2026-06-30",
})

for _, msg := range history.History {
    fmt.Println(msg["destination"], msg["status"])
}
```

### `Validate(destination)`

```go
result, err := client.Validate("98XXXXXXXX,12345,abc")
fmt.Println(result.Valid)   // ["97798XXXXXXXX"]
fmt.Println(result.Invalid) // ["12345", "abc"]
```

### `Usage(period)`

```go
usage, err := client.Usage("monthly")
fmt.Printf("Total: %d SMS, Rs. %s\n", usage.TotalSMS, usage.TotalCost)
```

## Error Handling

```go
result, err := client.Send("98XXXXXXXX", "Hello")
if err != nil {
    var smsErr *verifiedsms.Error
    if errors.As(err, &smsErr) {
        switch smsErr.StatusCode {
        case 400:
            fmt.Println("Bad request:", smsErr.Message)
        case 401:
            fmt.Println("Auth error:", smsErr.Message)
        case 402:
            fmt.Println("No balance:", smsErr.Message)
        case 403:
            fmt.Println("IP not allowed:", smsErr.Message)
        case 429:
            fmt.Println("Rate limited:", smsErr.Message)
        case 502:
            fmt.Println("Gateway error:", smsErr.Message)
            fmt.Println("Message ID:", smsErr.MessageID)
        default:
            fmt.Println("Error:", smsErr.Message)
        }
    }
}
```

## Webhook Verification

```go
func webhookHandler(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    signature := r.Header.Get("X-VerifiedSMS-Signature")

    if !verifiedsms.VerifyWebhook(string(body), signature, "YOUR_WEBHOOK_SECRET") {
        http.Error(w, "Unauthorized", 401)
        return
    }

    var data map[string]interface{}
    json.Unmarshal(body, &data)

    fmt.Printf("Delivery: %s -> %s\n", data["message_id"], data["status"])

    w.WriteHeader(200)
    w.Write([]byte("OK"))
}
```
