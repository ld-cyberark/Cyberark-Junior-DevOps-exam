import tarfile
import os

def backup_logs():
    log_dir = "./logs"
    backup_dir = "./backup_logs"
    os.makedirs(backup_dir, exist_ok=True)
    archive_name = os.path.join(backup_dir, "logs_backup.tar.gz")

    with tarfile.open(archive_name, "w:gz") as tar:
        for filename in os.listdir(log_dir):
            if filename.endswith(".log"):
                tar.add(os.path.join(log_dir, filename), arcname=filename)

    size = os.stat(archive_name).st_size
    if size > 1048576:
        print("WARNING: Archive size exceeds 1MB!")
    else:
        print("Backup created successfully:", archive_name)

if __name__ == "__main__":
    backup_logs()
