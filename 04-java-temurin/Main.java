public class Main {
    public static void main(String[] args) {
        String ver = System.getProperty("java.version");
        System.out.println("java-temurin: " + ver);
        if (!ver.startsWith("21.")) {
            System.exit(1);
        }
    }
}
