package main

import (
	"fmt"
	"time"
	"zenith_mq/zenith"
)

func main() {
	fmt.Println("Initializing ZenithMQ Go Pub/Sub Test...")

	// Publisher
	mqPub, err := zenith.NewZenithMQ("go_test_shm.bin", 1024*1024)
	if err != nil {
		panic(err)
	}
	// defer mqPub.Close() // Close will be handled by Publisher creation consuming shm

	pub, err := mqPub.CreatePublisher()
	if err != nil {
		panic(err)
	}
	defer pub.Close()

	// Subscriber
	mqSub, err := zenith.NewZenithMQ("go_test_shm.bin", 1024*1024)
	if err != nil {
		panic(err)
	}

	sub, err := mqSub.CreateSubscriber()
	if err != nil {
		panic(err)
	}
	defer sub.Close()

	msg := "Hello ZenithMQ"
	err = pub.Publish([]byte(msg))
	if err != nil {
		panic(err)
	}

	for i := 0; i < 10; i++ {
		recvMsg, err := sub.Receive()
		if err == nil {
			fmt.Printf("Received: %s\n", string(recvMsg.Payload))
			fmt.Printf("Sequence: %d\n", recvMsg.Sequence)
			fmt.Printf("Timestamp: %d\n", recvMsg.Timestamp)

			if string(recvMsg.Payload) == msg {
				fmt.Println("Test PASSED!")
				return
			}
		}

		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("Test FAILED: Timeout")
}
