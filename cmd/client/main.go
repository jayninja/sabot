package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"sabot/pkg/client"
	"sabot/pkg/common"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Welcome to Sabot Client")
	
	// Get server addresses
	serverAddrs := make([]string, common.NumServers)
	for i := 0; i < common.NumServers; i++ {
		fmt.Printf("Enter server %d address (e.g., localhost:8080): ", i)
		scanner.Scan()
		serverAddrs[i] = scanner.Text()
	}

	fmt.Print("Enter your identifier (e.g., email): ")
	scanner.Scan()
	identifier := scanner.Text()

	// Create a new client
	client, err := client.NewClient(identifier, serverAddrs)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Register with the servers
	err = client.Register()
	if err != nil {
		log.Fatalf("Failed to register: %v", err)
	}

	// Set the total number of clients and retrieval rates
	fmt.Print("Enter the total number of clients in the system: ")
	scanner.Scan()
	totalClients, err := strconv.Atoi(scanner.Text())
	if err != nil {
		log.Fatalf("Invalid number: %v", err)
	}
	client.TotalClients = totalClients

	fmt.Print("Enter the send rate (number of clients to contact per round): ")
	scanner.Scan()
	sendRate, err := strconv.Atoi(scanner.Text())
	if err != nil {
		log.Fatalf("Invalid number: %v", err)
	}
	client.SendRate = sendRate

	fmt.Print("Enter the receive rate (number of notifications to process per round): ")
	scanner.Scan()
	receiveRate, err := strconv.Atoi(scanner.Text())
	if err != nil {
		log.Fatalf("Invalid number: %v", err)
	}
	client.ReceiveRate = receiveRate

	// Main client loop
	for {
		fmt.Println("\nAvailable commands:")
		fmt.Println("1. Look up a client by email (legacy)")
		fmt.Println("2. Send a notification to a client (legacy)")
		fmt.Println("3. Check notifications (legacy)")
		fmt.Println("4. Sabot: Sender Retrieval")
		fmt.Println("5. Sabot: Sender Notification")
		fmt.Println("6. Sabot: Receiver Retrieval")
		fmt.Println("7. Sabot: Receiver Notification")
		fmt.Println("8. Sabot: Complete Protocol Flow")
		fmt.Println("9. Quit")
		fmt.Print("Enter your choice: ")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1": // Legacy: Lookup client
			fmt.Print("Enter email to look up: ")
			scanner.Scan()
			email := scanner.Text()
			
			info, err := client.LookupByIdentifier(email)
			if err != nil {
				fmt.Printf("Error looking up client: %v\n", err)
				continue
			}
			
			fmt.Printf("Found client: ID=%d, Email=%s\n", info.ID, info.Identifier)

		case "2": // Legacy: Send notification
			fmt.Print("Enter client ID to contact: ")
			scanner.Scan()
			idStr := scanner.Text()
			
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("Invalid ID")
				continue
			}
			
			err = client.SendNotification(id, client.TotalClients)
			if err != nil {
				fmt.Printf("Error sending notification: %v\n", err)
				continue
			}
			
			fmt.Println("Notification sent successfully")

		case "3": // Legacy: Check notifications
			senderIDs, err := client.CheckNotifications()
			if err != nil {
				fmt.Printf("Error checking notifications: %v\n", err)
				continue
			}
			
			if len(senderIDs) == 0 {
				fmt.Println("No notifications")
			} else {
				fmt.Println("Notifications from:")
				for _, id := range senderIDs {
					// Look up the sender's info
					sender, err := client.LookupByIndex(id)
					if err != nil {
						fmt.Printf("  Client ID %d (error looking up details)\n", id)
					} else {
						fmt.Printf("  Client ID %d (%s)\n", id, sender.Identifier)
					}
				}
			}

		case "4": // Sabot: Sender Retrieval
			fmt.Printf("Enter up to %d email addresses to contact (comma-separated): ", client.SendRate)
			scanner.Scan()
			emailsStr := scanner.Text()
			
			emails := strings.Split(emailsStr, ",")
			for i := range emails {
				emails[i] = strings.TrimSpace(emails[i])
			}
			
			contacts, err := client.SenderRetrieval(emails)
			if err != nil {
				fmt.Printf("Error in sender retrieval: %v\n", err)
				continue
			}
			
			fmt.Println("Retrieved contacts:")
			for _, contact := range contacts {
				fmt.Printf("  ID=%d, Email=%s\n", contact.ID, contact.Identifier)
			}

		case "5": // Sabot: Sender Notification
			fmt.Printf("Enter up to %d email addresses to contact (comma-separated): ", client.SendRate)
			scanner.Scan()
			emailsStr := scanner.Text()
			
			emails := strings.Split(emailsStr, ",")
			for i := range emails {
				emails[i] = strings.TrimSpace(emails[i])
			}
			
			contacts, err := client.SenderRetrieval(emails)
			if err != nil {
				fmt.Printf("Error in sender retrieval: %v\n", err)
				continue
			}
			
			err = client.SenderNotification(contacts)
			if err != nil {
				fmt.Printf("Error in sender notification: %v\n", err)
				continue
			}
			
			fmt.Println("Sender notification sent successfully")

		case "6": // Sabot: Receiver Retrieval
			senderIndices, err := client.ReceiverRetrieval()
			if err != nil {
				fmt.Printf("Error in receiver retrieval: %v\n", err)
				continue
			}
			
			if len(senderIndices) == 0 {
				fmt.Println("No notifications")
			} else {
				fmt.Println("Notifications from:")
				for _, id := range senderIndices {
					fmt.Printf("  Client ID %d\n", id)
				}
			}

		case "7": // Sabot: Receiver Notification
			senderIndices, err := client.ReceiverRetrieval()
			if err != nil {
				fmt.Printf("Error in receiver retrieval: %v\n", err)
				continue
			}
			
			if len(senderIndices) == 0 {
				fmt.Println("No notifications to acknowledge")
				continue
			}
			
			fmt.Println("Acknowledging notifications from:")
			for _, id := range senderIndices {
				fmt.Printf("  Client ID %d\n", id)
			}
			
			err = client.ReceiverNotification(senderIndices)
			if err != nil {
				fmt.Printf("Error in receiver notification: %v\n", err)
				continue
			}
			
			fmt.Println("Receiver notification sent successfully")

		case "8": // Sabot: Complete Protocol Flow
			fmt.Printf("Enter up to %d email addresses to contact (comma-separated): ", client.SendRate)
			scanner.Scan()
			emailsStr := scanner.Text()
			
			emails := strings.Split(emailsStr, ",")
			for i := range emails {
				emails[i] = strings.TrimSpace(emails[i])
			}
			
			// Step 1: Sender Retrieval
			fmt.Println("Step 1: Sender Retrieval")
			contacts, err := client.SenderRetrieval(emails)
			if err != nil {
				fmt.Printf("Error in sender retrieval: %v\n", err)
				continue
			}
			
			fmt.Println("Retrieved contacts:")
			for _, contact := range contacts {
				fmt.Printf("  ID=%d, Email=%s\n", contact.ID, contact.Identifier)
			}
			
			// Step 2: Sender Notification
			fmt.Println("Step 2: Sender Notification")
			err = client.SenderNotification(contacts)
			if err != nil {
				fmt.Printf("Error in sender notification: %v\n", err)
				continue
			}
			
			fmt.Println("Sender notification sent successfully")
			
			// Step 3: Receiver Retrieval
			fmt.Println("Step 3: Receiver Retrieval")
			senderIndices, err := client.ReceiverRetrieval()
			if err != nil {
				fmt.Printf("Error in receiver retrieval: %v\n", err)
				continue
			}
			
			if len(senderIndices) == 0 {
				fmt.Println("No notifications")
			} else {
				fmt.Println("Notifications from:")
				for _, id := range senderIndices {
					fmt.Printf("  Client ID %d\n", id)
				}
			}
			
			// Step 4: Receiver Notification
			fmt.Println("Step 4: Receiver Notification")
			if len(senderIndices) > 0 {
				err = client.ReceiverNotification(senderIndices)
				if err != nil {
					fmt.Printf("Error in receiver notification: %v\n", err)
					continue
				}
				
				fmt.Println("Receiver notification sent successfully")
			} else {
				fmt.Println("No notifications to acknowledge")
			}
			
			fmt.Println("Protocol flow completed successfully")

		case "9": // Quit
			fmt.Println("Goodbye!")
			return
			
		default:
			fmt.Println("Invalid choice")
		}
	}
}
