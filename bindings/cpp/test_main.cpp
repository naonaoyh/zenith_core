#include <iostream>
#include <thread>
#include <chrono>
#include "zenith_mq.h"

int main() {
    try {
        std::cout << "Initializing ZenithMQ C++ Pub/Sub Test..." << std::endl;

        // We need two separate ZenithMQ instances (handles) for Pub and Sub 
        // because creating a Publisher/Subscriber consumes the handle.
        
        zenith::ZenithMQ mq_pub("test_cpp_shm.bin", 1024 * 1024);
        zenith::Publisher pub = mq_pub.createPublisher();

        zenith::ZenithMQ mq_sub("test_cpp_shm.bin", 1024 * 1024);
        zenith::Subscriber sub = mq_sub.createSubscriber();

        std::string msg = "Hello from C++ Pub/Sub";
        std::cout << "Publishing: " << msg << std::endl;
        
        if (pub.publish(msg)) {
            std::cout << "Publish success" << std::endl;
        } else {
            std::cerr << "Publish failed" << std::endl;
            return 1;
        }

        zenith::Message received;
        int retries = 10;
        while (retries-- > 0) {
            if (sub.receive(received)) {
                std::string payload_str(received.payload.begin(), received.payload.end());
                std::cout << "Received: " << payload_str << std::endl;
                std::cout << "Sequence: " << received.header.sequence << std::endl;
                std::cout << "Timestamp: " << received.header.timestamp << std::endl;
                
                if (payload_str == msg) {
                    std::cout << "Test PASSED!" << std::endl;
                    return 0;
                }
            }
            std::this_thread::sleep_for(std::chrono::milliseconds(100));
        }

        std::cerr << "Test FAILED: Timeout" << std::endl;
        return 1;
    } catch (const std::exception& e) {
        std::cerr << "Error: " << e.what() << std::endl;
        return 1;
    }
}
