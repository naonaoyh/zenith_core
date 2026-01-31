package zenith

// #cgo LDFLAGS: -L${SRCDIR}/../../../target/release -lzenith_core
// #include <stdlib.h>
// #include <stdint.h>
//
// struct FfiMessage {
//     uint32_t magic;
//     uint16_t version;
//     uint16_t flags;
//     uint64_t timestamp;
//     uint64_t sequence;
//     uint32_t payload_len;
//     uint32_t topic_hash;
// };
//
// extern void* zenith_shm_open(const char* path, size_t size);
// extern void zenith_shm_free(void* shm);
// extern void* zenith_queue_init(void* shm);
// extern void zenith_queue_free(void* queue);
// extern intptr_t zenith_queue_write(void* queue, const uint8_t* data, size_t len);
// extern intptr_t zenith_queue_read(void* queue, uint8_t* buf, size_t len);
//
// extern void* zenith_publisher_init(void* queue);
// extern void zenith_publisher_free(void* publisher);
// extern int64_t zenith_publisher_publish(void* publisher, const uint8_t* data, size_t len);
//
// extern void* zenith_subscriber_init(void* queue);
// extern void zenith_subscriber_free(void* subscriber);
// extern int64_t zenith_subscriber_receive(void* subscriber, struct FfiMessage* header_out, uint8_t* buf, size_t len);
import "C"
import (
	"errors"
	"unsafe"
)

type ZenithMQ struct {
	shmPath string
	shmSize int
	shm     unsafe.Pointer
}

func NewZenithMQ(path string, size int) (*ZenithMQ, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	shm := C.zenith_shm_open(cPath, C.size_t(size))
	if shm == nil {
		return nil, errors.New("failed to open shared memory")
	}

	return &ZenithMQ{
		shmPath: path,
		shmSize: size,
		shm:     shm,
	}, nil
}

func (z *ZenithMQ) Close() {
	if z.shm != nil {
		C.zenith_shm_free(z.shm)
		z.shm = nil
	}
}

type Publisher struct {
	handle unsafe.Pointer
}

func (z *ZenithMQ) CreatePublisher() (*Publisher, error) {
	queue := C.zenith_queue_init(z.shm)
	if queue == nil {
		return nil, errors.New("failed to init queue")
	}
	z.shm = nil // Consumed

	pub := C.zenith_publisher_init(queue)
	if pub == nil {
		return nil, errors.New("failed to init publisher")
	}
	return &Publisher{handle: pub}, nil
}

func (p *Publisher) Close() {
	if p.handle != nil {
		C.zenith_publisher_free(p.handle)
		p.handle = nil
	}
}

func (p *Publisher) Publish(data []byte) error {
	cData := (*C.uint8_t)(unsafe.Pointer(&data[0]))
	res := C.zenith_publisher_publish(p.handle, cData, C.size_t(len(data)))
	if res < 0 {
		return errors.New("publish failed")
	}
	return nil
}

type Subscriber struct {
	handle unsafe.Pointer
}

type Message struct {
	Payload   []byte
	Sequence  uint64
	Timestamp uint64
}

func (z *ZenithMQ) CreateSubscriber() (*Subscriber, error) {
	queue := C.zenith_queue_init(z.shm)
	if queue == nil {
		return nil, errors.New("failed to init queue")
	}
	z.shm = nil // Consumed

	sub := C.zenith_subscriber_init(queue)
	if sub == nil {
		return nil, errors.New("failed to init subscriber")
	}
	return &Subscriber{handle: sub}, nil
}

func (s *Subscriber) Close() {
	if s.handle != nil {
		C.zenith_subscriber_free(s.handle)
		s.handle = nil
	}
}

func (s *Subscriber) Receive() (*Message, error) {
	var header C.struct_FfiMessage
	buf := make([]byte, 4096)
	cBuf := (*C.uint8_t)(unsafe.Pointer(&buf[0]))

	res := C.zenith_subscriber_receive(s.handle, &header, cBuf, C.size_t(len(buf)))
	if res < 0 {
		return nil, errors.New("receive failed")
	}

	return &Message{
		Payload:   buf[:res],
		Sequence:  uint64(header.sequence),
		Timestamp: uint64(header.timestamp),
	}, nil
}
