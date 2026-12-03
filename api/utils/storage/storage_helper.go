package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"01cloud-api/api/utils/helper"

	"cloud.google.com/go/storage"
	"github.com/gosimple/slug"
	"github.com/sirupsen/logrus"
	"google.golang.org/api/option"
)

func CreateStorageClient() (*storage.Client, error) {
	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		logrus.Error("Could not create storage Client:", err)
	}
	return client, err
}

func CreateStorageClientWithCredential(credentialFile string) (*storage.Client, error) {
	ctx := context.Background()
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(credentialFile)) //nolint:staticcheck // follow-up: WithAuthCredentialsFile needs the credential type; restricting it would change behavior
	if err != nil {
		logrus.Error("Could not create storage Client:", err)
	}
	return client, err
}

func CreateBucket(client *storage.Client, project string, bucketName string) error {
	ctx := context.Background()
	bucket := client.Bucket(bucketName)
	ctx, cancel := context.WithTimeout(ctx, time.Second*20)
	defer cancel()
	if err := bucket.Create(ctx, project, nil); err != nil {
		return err
	}
	return nil
}
func DownloadFile(client *storage.Client, bucket, object string) (string, error) {
	ctx := context.Background()
	rc, err := client.Bucket(bucket).Object(object).NewReader(ctx)
	if err != nil {
		return "", err
	}
	path := "./temp/terraform/" + bucket + "/" + object
	tarPath := fmt.Sprintf("%s/%s.tgz", path, object)
	helper.ExtractTarGz(rc, path)
	if _, er := os.Stat(path + "/s3"); er == nil {
		_ = os.Remove(path + "/s3/zerone-devops-lab.json")
		_ = os.RemoveAll(path + "/s3/.terraform")
		_ = os.Remove(path + "/s3/values.schema.json")
		_ = os.Remove(path + "/s3/credentials.json")
		err = helper.CreateTarFile(path+"/s3", tarPath)
	} else {
		_ = os.Remove(path + "/zerone-devops-lab.json")
		_ = os.RemoveAll(path + "/.terraform")
		_ = os.Remove(path + "/values.schema.json")
		_ = os.Remove(path + "/credentials.json")
		err = helper.CreateTarFile(path, tarPath)
	}
	if err != nil {
		return "", err
	}
	_ = helper.CreateIfNotExists(fmt.Sprintf("/data/uploads/terraform/%s/", bucket), 0775)
	downloadPath := fmt.Sprintf("/data/uploads/terraform/%s/%s.tgz", bucket, object)
	_, err = copyFile(tarPath, downloadPath)
	if err != nil {
		return "", err
	}
	downloadUrl := fmt.Sprintf("%s/uploads/terraform/%s/%s.tgz", os.Getenv("BASE_URL"), bucket, object)
	return downloadUrl, nil
}
func DownloadKubeConfigFile(client *storage.Client, bucket, object, name string) (string, error) {
	ctx := context.Background()
	rc, err := client.Bucket(bucket).Object(object).NewReader(ctx)
	if err != nil {
		return "", err
	}
	path := "./temp/terraform/" + bucket + "/" + object
	helper.ExtractTarGz(rc, path)
	_ = helper.CreateIfNotExists(fmt.Sprintf("/data/config/%s/%s/", bucket, object), 0775)
	downloadPath := fmt.Sprintf("/data/config/%s/%s/kubeconfig", bucket, object)
	if _, err = os.Stat(path + "/s3"); err == nil {
		_, err = copyFile(fmt.Sprintf("%s/s3/kubeconfig_%s", path, slug.Make(name)), downloadPath)
	} else {
		_, err = copyFile(fmt.Sprintf("%s/kubeconfig_%s", path, slug.Make(name)), downloadPath)
	}
	if err != nil {
		return "", err
	}
	return downloadPath, nil
}

func DeleteFile(client *storage.Client, bucket, object string) {
	ctx := context.Background()
	_ = client.Bucket(bucket).Object(object).Delete(ctx)
}
func UploadFile(client *storage.Client, bucket, object string, filePath string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("os.Open: %v", err)
	}
	defer f.Close()
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, time.Second*60)
	defer cancel()
	_ = client.Bucket(bucket).Object(object).Delete(ctx)
	wc := client.Bucket(bucket).Object(object).NewWriter(ctx)
	if _, err = io.Copy(wc, f); err != nil {
		return fmt.Errorf("io.Copy: %v", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("Writer.Close: %v", err)
	}
	logrus.Info("File uploaded")
	return nil
}

// copyFile copies the contents of src to dst and returns the number of bytes
// copied. It keeps the semantics of the former docker/docker
// pkg/fileutils.CopyFile: copying a file onto itself is a no-op, and an
// existing dst is removed before it is recreated.
func copyFile(src, dst string) (n int64, err error) {
	cleanSrc := filepath.Clean(src)
	cleanDst := filepath.Clean(dst)
	if cleanSrc == cleanDst {
		return 0, nil
	}
	sf, err := os.Open(cleanSrc)
	if err != nil {
		return 0, err
	}
	defer func() { _ = sf.Close() }()
	if err := os.Remove(cleanDst); err != nil && !os.IsNotExist(err) {
		return 0, err
	}
	df, err := os.Create(cleanDst)
	if err != nil {
		return 0, err
	}
	defer func() {
		if cerr := df.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	return io.Copy(df, sf)
}
