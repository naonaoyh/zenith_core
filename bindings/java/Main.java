import com.zenith.ZenithMQ;
import java.nio.charset.StandardCharsets;

public class Main {
    public static void main(String[] args) {
        System.out.println("Initializing ZenithMQ Java Binding Test...");

        String path = "java_test_shm.bin";
        long size = 4096;

        try {
            ZenithMQ mq = new ZenithMQ(path, size);

            String msg = "Hello from Java";
            byte[] data = msg.getBytes(StandardCharsets.UTF_8);

            System.out.println("Writing: " + msg);
            int written = mq.write(data);
            System.out.println("Written " + written + " bytes");

            byte[] buf = new byte[1024];
            int read = mq.read(buf);

            if (read > 0) {
                String readMsg = new String(buf, 0, read, StandardCharsets.UTF_8);
                System.out.println("Read: " + readMsg);

                if (msg.equals(readMsg)) {
                    System.out.println("Test PASSED!");
                } else {
                    System.out.println("Test FAILED: Content mismatch");
                }
            } else {
                System.out.println("Test FAILED: Read returned " + read);
            }

            mq.close();

        } catch (Exception e) {
            e.printStackTrace();
        }
    }
}
