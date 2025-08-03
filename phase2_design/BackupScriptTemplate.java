import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.util.zip.GZIPOutputStream;
import java.util.zip.ZipEntry;
import java.util.zip.ZipOutputStream;

public class BackupScriptTemplate {

    public static void main(String[] args) throws IOException {
        File logDir = new File("./logs");
        File backupDir = new File("./backup_logs");
        if (!backupDir.exists()) backupDir.mkdir();

        File archive = new File(backupDir, "logs_backup.zip");
        ZipOutputStream zos = new ZipOutputStream(new FileOutputStream(archive));

        for (File file : logDir.listFiles()) {
            if (file.getName().endsWith(".log")) {
                FileInputStream fis = new FileInputStream(file);
                zos.putNextEntry(new ZipEntry(file.getName()));
                byte[] buffer = new byte[1024];
                int length;
                while ((length = fis.read(buffer)) >= 0) {
                    zos.write(buffer, 0, length);
                }
                zos.closeEntry();
                fis.close();
            }
        }
        zos.close();
        long size = archive.length();
        if (size > 1048576) {
            System.out.println("WARNING: Archive size exceeds 1MB!");
        } else {
            System.out.println("Backup created successfully: " + archive.getPath());
        }
    }
}
