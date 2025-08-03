import java.io.IOException;

public class ModerateApp {
    public static void main(String[] args) throws IOException {
        ProcessBuilder pb = new ProcessBuilder("curl", "--version");
        try {
            Process p = pb.start();
            int exitCode = p.waitFor();
            if (exitCode != 0) System.out.println("Curl failed.");
        } catch (Exception e) {
            System.out.println("Curl missing: " + e.toString());
            System.exit(1);
        }

        String apiKey = System.getenv("API_KEY");
        if (apiKey == null) {
            throw new RuntimeException("Missing");
        }

        System.out.println("App logic here...");
    }
}
