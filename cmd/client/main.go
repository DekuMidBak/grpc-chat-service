package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/DekuMidBak/grpc-chat-service/proto"
	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := proto.NewChatServiceClient(conn)
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Simple gRPC chat client")
	fmt.Println("Commands: send <username> <message> | list <limit> | exit")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		line := scanner.Text()
		parts := strings.SplitN(line, " ", 3)
		if len(parts) == 0 {
			continue
		}

		cmd := parts[0]

		switch cmd {
		case "send":
			if len(parts) < 3 {
				fmt.Println("Usage: send <username> <message>")
				continue
			}
			username := parts[1]
			text := parts[2]
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
			defer cancel()
			resp, err := client.SendMessage(ctx, &proto.SendMessageRequest{
				Username: username,
				Text:     text,
			})
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Sent message ID:", resp.Message.Id)

		case "list":
			if len(parts) < 2 {
				fmt.Println("Usage: list <limit>")
				continue
			}
			limit, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Invalid limit")
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
			defer cancel()
			resp, err := client.GetMessages(ctx, &proto.GetMessagesRequest{
				Limit: int64(limit),
			})
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			fmt.Println("Last messages:")
			for _, m := range resp.Messages {
				t := time.Unix(m.CreatedAt, 0).Format("15:04:05")
				fmt.Printf("[%s] %s: %s\n", t, m.Username, m.Text)
			}

		case "exit":
			fmt.Println("Exiting")
			return

		default:
			fmt.Println("Unknown command")
		}
	}
}