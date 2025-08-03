package main

import (
    "archive/zip"
    "fmt"
    "io"
    "os"
    "path/filepath"
)

func ZipFiles(filename string, files []string) error {
    newZipFile, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer newZipFile.Close()

    zipWriter := zip.NewWriter(newZipFile)
    defer zipWriter.Close()

    for _, file := range files {
        if err := AddFileToZip(zipWriter, file); err != nil {
            return err
        }
    }
    return nil
}

func AddFileToZip(zipWriter *zip.Writer, filename string) error {
    fileToZip, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer fileToZip.Close()

    info, err := fileToZip.Stat()
    if err != nil {
        return err
    }

    header, err := zip.FileInfoHeader(info)
    if err != nil {
        return err
    }
    header.Name = filepath.Base(filename)
    header.Method = zip.Deflate

    writer, err := zipWriter.CreateHeader(header)
    if err != nil {
        return err
    }
    _, err = io.Copy(writer, fileToZip)
    return err
}

func main() {
    logDir := "./logs"
    backupDir := "./backup_logs"
    os.MkdirAll(backupDir, 0755)

    var files []string
    err := filepath.Walk(logDir, func(path string, info os.FileInfo, err error) error {
        if !info.IsDir() && filepath.Ext(path) == ".log" {
            files = append(files, path)
        }
        return nil
    })
    if err != nil {
        fmt.Println("Error reading logs:", err)
        return
    }

    archiveName := filepath.Join(backupDir, "logs_backup.zip")
    err = ZipFiles(archiveName, files)
    if err != nil {
        fmt.Println("Error creating archive:", err)
        return
    }

    info, err := os.Stat(archiveName)
    if err != nil {
        fmt.Println("Error reading archive info:", err)
        return
    }
    if info.Size() > 1048576 {
        fmt.Println("WARNING: Archive size exceeds 1MB!")
    } else {
        fmt.Println("Backup created successfully:", archiveName)
    }
}
