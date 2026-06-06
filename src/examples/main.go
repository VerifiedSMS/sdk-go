package main

import (
	"fmt"
	"log"

	"github.com/VerifiedSMS/sdk-go"
)

func main() {
	client := verifiedsms.NewClient("YOUR_API_KEY")

	// Send SMS
	result, err := client.Send("98XXXXXXXX", "Hello from VerifiedSMS Go SDK!", nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Message ID:", result.MessageID)
	fmt.Println("SMS Count: ", result.SMSCount)
	fmt.Println("Cost:      Rs.", result.Cost)
	fmt.Println("Balance:   Rs.", result.NewBalance)
	fmt.Println()

	// Send to multiple numbers
	bulk, err := client.Send("98XXXXXXXX,97798YYYYYYYY", "Bulk SMS", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Bulk sent: %d segments, Rs. %s\n\n", bulk.SMSCount, bulk.Cost)

	// Send Unicode (Nepali)
	unicode, err := client.Send("98XXXXXXXX", "नमस्ते! तपाईंलाई स्वागत छ।", &verifiedsms.SendOptions{Type: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Unicode SMS: %d segments\n\n", unicode.SMSCount)

	// Send sensitive (OTP)
	otp, err := client.Send("98XXXXXXXX", "Your OTP is 456789", &verifiedsms.SendOptions{Sensitive: true})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("OTP sent:", otp.MessageID)

	// Check status
	status, err := client.Status(result.MessageID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\nDelivery Status:", status.DeliveryStatus)
}
