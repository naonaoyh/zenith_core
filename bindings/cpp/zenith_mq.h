#pragma once

#include <cstdint>
#include <cstddef>
#include <string>
#include <vector>
#include <stdexcept>

extern "C" {
    struct ShmTransport;
    struct SharedQueue;

    ShmTransport* zenith_shm_open(const char* path, size_t size);
    void zenith_shm_free(ShmTransport* shm);

    SharedQueue* zenith_queue_init(ShmTransport* shm);
    void zenith_queue_free(SharedQueue* queue);

    intptr_t zenith_queue_write(SharedQueue* queue, const uint8_t* data, size_t len);
    intptr_t zenith_queue_read(SharedQueue* queue, uint8_t* buf, size_t len);

    // Pub/Sub FFI
    void* zenith_publisher_init(void* queue);
    void zenith_publisher_free(void* publisher);
    int64_t zenith_publisher_publish(void* publisher, const uint8_t* data, size_t len);

    void* zenith_subscriber_init(void* queue);
    void zenith_subscriber_free(void* subscriber);
    
    struct FfiMessage {
        uint32_t magic;
        uint16_t version;
        uint16_t flags;
        uint64_t timestamp;
        uint64_t sequence;
        uint32_t payload_len;
        uint32_t topic_hash;
    };

    int64_t zenith_subscriber_receive(void* subscriber, FfiMessage* header_out, uint8_t* buf, size_t len);
}

namespace zenith {

    struct Message {
        FfiMessage header;
        std::vector<uint8_t> payload;
    };

    class Publisher {
    private:
        void* publisher_handle;
    public:
        Publisher(void* queue_handle) {
            // queue_handle is consumed by zenith_publisher_init
            publisher_handle = zenith_publisher_init(queue_handle);
        }
        ~Publisher() {
            if (publisher_handle) zenith_publisher_free(publisher_handle);
        }
        bool publish(const std::string& data) {
            return zenith_publisher_publish(publisher_handle, (const uint8_t*)data.c_str(), data.length()) >= 0;
        }
    };

    class Subscriber {
    private:
        void* subscriber_handle;
    public:
        Subscriber(void* queue_handle) {
            subscriber_handle = zenith_subscriber_init(queue_handle);
        }
        ~Subscriber() {
            if (subscriber_handle) zenith_subscriber_free(subscriber_handle);
        }
        bool receive(Message& msg) {
            msg.payload.resize(4096); // Max size for now
            int64_t len = zenith_subscriber_receive(subscriber_handle, &msg.header, msg.payload.data(), msg.payload.size());
            if (len >= 0) {
                msg.payload.resize(len);
                return true;
            }
            return false;
        }
    };

    class ZenithMQ {
    private:
        void* shm_handle;
    public:
        ZenithMQ(const std::string& path, size_t size) {
            shm_handle = zenith_shm_open(path.c_str(), size);
            if (!shm_handle) {
                throw std::runtime_error("Failed to open shared memory");
            }
        }

        ~ZenithMQ() {
            if (shm_handle) zenith_shm_free((ShmTransport*)shm_handle);
        }

        // Factory methods
        Publisher createPublisher() {
            void* queue = zenith_queue_init((ShmTransport*)shm_handle);
            if (!queue) throw std::runtime_error("Failed to init queue");
            shm_handle = nullptr; // Consumed
            return Publisher(queue);
        }

        Subscriber createSubscriber() {
            void* queue = zenith_queue_init((ShmTransport*)shm_handle);
            if (!queue) throw std::runtime_error("Failed to init queue");
            shm_handle = nullptr; // Consumed
            return Subscriber(queue);
        }
    };

} // namespace zenith
