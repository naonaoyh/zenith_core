package com.zenith;

public class ZenithMQ {
    static {
        System.loadLibrary("zenith_core");
    }

    private long shmPtr;
    private long queuePtr;

    public ZenithMQ(String path, long size) {
        shmPtr = openShm(path, size);
        if (shmPtr == 0) {
            throw new RuntimeException("Failed to open shared memory");
        }
        queuePtr = initQueue(shmPtr);
        if (queuePtr == 0) {
            throw new RuntimeException("Failed to initialize queue");
        }
    }

    public void close() {
        if (queuePtr != 0) {
            freeQueue(queuePtr);
            queuePtr = 0;
        }
        // shmPtr is consumed by initQueue in Rust logic, so we don't free it separately here 
        // unless initQueue failed, but we throw then.
        // Actually, my Rust JNI implementation for initQueue consumes the box.
    }

    public int write(byte[] data) {
        return writeQueue(queuePtr, data);
    }

    public int read(byte[] buf) {
        return readQueue(queuePtr, buf);
    }

    private native long openShm(String path, long size);
    private native long initQueue(long shmPtr);
    private native void freeQueue(long queuePtr);
    private native int writeQueue(long queuePtr, byte[] data);
    private native int readQueue(long queuePtr, byte[] buf);
}
