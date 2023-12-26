///////////////////////////////////////////////////////////////////////////////
//
// Copyright (c) 2019-present ApulisAI Technology (Shenzhen) Incorporated. All Rights Reserved
//
//
// Distributed under the MIT License (http://opensource.org/licenses/MIT)
//
///////////////////////////////////////////////////////////////////////////////

package s3

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"github.com/apulisai/sdk/go-utils/storage/comm"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// 12 retries works out to ~5 mins of total backoff time, though AWS randomizes
// the backoff to some extent so it may be as low as 4 or as high as 8 minutes
const maxRetries = 12

type MethodBackendS3 struct {
	Client *s3.S3
	Cfg    comm.HandlerCfg
}

/*
func (s *MethodBackendS3) Init(cfg comm.HandlerCfg) error {
	s.Cfg = cfg

	// Load the Shared AWS Configuration (~/.aws/config)
	// Load the Shared AWS Credentials (~/.aws/credentials)
	s3config, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return err
	}

	s.Client = s3.NewFromConfig(s3config)
	return nil
}
*/

func (s *MethodBackendS3) Init(cfg comm.HandlerCfg) error {
	awsConfig := NewAwsConfig(
		cfg.S3Conf.AccessKey,
		cfg.S3Conf.SecretKey,
		"",
		"us-east-1",
		cfg.S3Conf.Endpoint,
		true,
		true,
	)
	sess, err := session.NewSession(awsConfig)
	if err != nil {
		return errors.New(fmt.Sprintf("create s3 session failed: %v", err))
	}
	s.Client = s3.New(sess, awsConfig)
	result, err := s.Client.ListBuckets(nil)
	if err != nil {
		return errors.New(fmt.Sprintf("Unable to list buckets, %v", err))
	}
	fmt.Println("S3 client is successful")
	fmt.Println("S3 Buckets:")
	for _, b := range result.Buckets {
		fmt.Printf("* %s created on %s\n", aws.StringValue(b.Name), aws.TimeValue(b.CreationDate))
	}
	return nil
}

func NewAwsConfig(
	accessKey string,
	secretKey string,
	sessionToken string,
	regionName string,
	endpoint string,
	disableSSL bool,
	skipSSLVerification bool,
) *aws.Config {
	var creds *credentials.Credentials

	if accessKey == "" && secretKey == "" {
		creds = credentials.AnonymousCredentials
	} else {
		creds = credentials.NewStaticCredentials(accessKey, secretKey, sessionToken)
	}

	if len(regionName) == 0 {
		regionName = "us-east-1"
	}

	/*
		var httpClient *http.Client
		if skipSSLVerification {
			transport := http.DefaultTransport.(*http.Transport).Clone()
			transport.MaxIdleConns = 100
			transport.MaxConnsPerHost = 100
			transport.MaxIdleConnsPerHost = 100
			transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
			httpClient = &http.Client{
				Timeout:   60 * time.Second,
				Transport: transport,
			}
		} else {
			transport := http.DefaultTransport.(*http.Transport).Clone()
			transport.MaxIdleConns = 100
			transport.MaxConnsPerHost = 100
			transport.MaxIdleConnsPerHost = 100
			httpClient = &http.Client{
				Timeout:   60 * time.Second,
				Transport: transport,
			}
		}
	*/
	var httpClient *http.Client
	if skipSSLVerification {
		httpClient = &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}}
	} else {
		httpClient = http.DefaultClient
	}

	awsConfig := &aws.Config{
		Region:           aws.String(regionName),
		Credentials:      creds,
		S3ForcePathStyle: aws.Bool(true),
		MaxRetries:       aws.Int(maxRetries),
		DisableSSL:       aws.Bool(disableSSL),
		HTTPClient:       httpClient,
	}

	if len(endpoint) != 0 {
		endpoint := fmt.Sprintf("%s", endpoint)
		awsConfig.Endpoint = &endpoint
	}

	return awsConfig
}

func (s *MethodBackendS3) StoreFile(localFilePath string, dst string, perm os.FileMode) error {
	if !s.isValidSchema(dst) {
		return comm.ErrTypeInvalidSchema
	}

	bucket, err := s.getBucket(dst)
	if err != nil {
		return err
	}

	key, err := s.getObject(dst)
	if err != nil {
		return err
	}

	input := &s3.PutObjectInput{
		Bucket: &bucket,
		Key:    &key,
	}
	if s.Cfg.Debug {
		req, _ := s.Client.PutObjectRequest(input)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	if !strings.HasSuffix(localFilePath, comm.SLASH) {
		f, err := os.Open(localFilePath)
		if err != nil {
			return err
		}
		defer f.Close()
		input.Body = f
	}

	err = s.autoCreateBucket(bucket)
	if err != nil {
		return err
	}

	result, err := s.Client.PutObject(input)
	if err != nil {
		return err
	}

	if s.Cfg.Debug {
		fmt.Printf("PubObject result = %+v", result)
	}
	return err
}

func (s *MethodBackendS3) StoreFileFromReader(reader io.Reader, dst string, perm os.FileMode) error {
	if !s.isValidSchema(dst) {
		return comm.ErrTypeInvalidSchema
	}

	bucket, err := s.getBucket(dst)
	if err != nil {
		return err
	}

	key, err := s.getObject(dst)
	if err != nil {
		return err
	}

	readerBytes, err := ioutil.ReadAll(reader)
	if err != nil {
		return err
	}

	err = s.autoCreateBucket(bucket)
	if err != nil {
		return err
	}

	input := &s3.PutObjectInput{
		Bucket: &bucket,
		Key:    &key,
		Body:   bytes.NewReader(readerBytes),
	}

	if s.Cfg.Debug {
		req, _ := s.Client.PutObjectRequest(input)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	result, err := s.Client.PutObject(input)
	if err != nil {
		return err
	}

	if s.Cfg.Debug {
		fmt.Printf("PubObject result = %+v", result)
	}
	return err
}

func (s *MethodBackendS3) GetFile(src string, dstLocalPath string, perm os.FileMode) error {
	if !s.isValidSchema(src) {
		return comm.ErrTypeInvalidSchema
	}

	if s.isFileExist(dstLocalPath) {
		return comm.ErrTypeDstFileExist
	}

	bucket, err := s.getBucket(src)
	if err != nil {
		return err
	}

	key, err := s.getObject(src)
	if err != nil {
		return err
	}

	input := &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.GetObjectRequest(input)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	result, err := s.Client.GetObject(input)
	if err != nil {
		return err
	}

	if s.Cfg.Debug {
		fmt.Printf("getObject result = %+v", result)
	}

	content, err := ioutil.ReadAll(result.Body)
	if err != nil {
		return err
	}
	defer result.Body.Close()

	err = ioutil.WriteFile(dstLocalPath, content, perm)
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	return err
}

func (s *MethodBackendS3) GetFileInfo(src string) (comm.FileInfo, error) {
	if !s.isValidSchema(src) {
		return comm.FileInfo{}, comm.ErrTypeInvalidSchema
	}
	bucket, err := s.getBucket(src)
	if err != nil {
		return comm.FileInfo{}, err
	}
	key, err := s.getObject(src)
	if err != nil {
		return comm.FileInfo{}, err
	}
	input := &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.GetObjectRequest(input)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	result, err := s.Client.GetObject(input)
	if err != nil {
		return comm.FileInfo{}, err
	}

	if s.Cfg.Debug {
		fmt.Printf("getObject result = %+v", result)
	}
	return comm.FileInfo{
		Name:     strings.Split(key, comm.SLASH)[len(strings.Split(key, comm.SLASH))-1],
		ModeTime: *result.LastModified,
		Size:     *result.ContentLength,
	}, nil
}

func (s *MethodBackendS3) OpenFile(src string) (io.ReadCloser, error) {
	if !s.isValidSchema(src) {
		return nil, comm.ErrTypeInvalidSchema
	}

	bucket, err := s.getBucket(src)
	if err != nil {
		return nil, err
	}

	key, err := s.getObject(src)
	if err != nil {
		return nil, err
	}

	input := &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.GetObjectRequest(input)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	result, err := s.Client.GetObject(input)
	if err != nil {
		return nil, err
	}

	if s.Cfg.Debug {
		fmt.Printf("getObject result = %+v", result)
	}

	return result.Body, nil
}

func (s *MethodBackendS3) CopyFile(src string, dst string) error {
	if !s.isValidSchema(src) || !s.isValidSchema(dst) {
		return comm.ErrTypeInvalidSchema
	}

	srcObjWithBucket, err := comm.GetSchemaFile(src)
	if err != nil {
		return err
	}

	dstBucket, err := s.getBucket(dst)
	if err != nil {
		return err
	}

	dstObject, err := s.getObject(dst)
	if err != nil {
		return err
	}

	input := &s3.CopyObjectInput{
		Bucket:     &dstBucket,
		Key:        &dstObject,
		CopySource: &srcObjWithBucket,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.CopyObjectRequest(input)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	result, err := s.Client.CopyObject(input)
	if err != nil {
		return err
	}

	if s.Cfg.Debug {
		fmt.Printf("copyObject result = %+v", result)
	}
	return nil
}

func (s *MethodBackendS3) MoveFile(src string, dst string) error {
	/*
		bucket, err := s.getBucket(dst)
		if err != nil {
			return err
		}
		err = s.autoCreateBucket(bucket)
		if err != nil {
			return err
		}
	*/
	err := s.CopyFile(src, dst)
	if err != nil {
		return err
	}
	_ = s.DeleteFile(src)
	return nil
}

func (s *MethodBackendS3) DeleteFile(dst string) error {
	if !s.isValidSchema(dst) {
		return comm.ErrTypeInvalidSchema
	}

	bucket, err := s.getBucket(dst)
	if err != nil {
		return err
	}

	object, err := s.getObject(dst)
	if err != nil {
		return err
	}

	input := &s3.DeleteObjectInput{
		Bucket: &bucket,
		Key:    &object,
	}

	result, err := s.Client.DeleteObject(input)
	if err != nil {
		return err
	}

	if s.Cfg.Debug {
		req, _ := s.Client.DeleteObjectRequest(input)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	if s.Cfg.Debug {
		fmt.Printf("DeleteObject result = %+v", result)
	}
	return nil
}

func (s *MethodBackendS3) CopyDir(srcDir string, dstDir string) error {
	if !s.isValidSchema(srcDir) || !s.isValidSchema(dstDir) {
		return comm.ErrTypeInvalidSchema
	}
	srcDir = comm.ToDirPath(srcDir)
	dstDir = comm.ToDirPath(dstDir)
	srcBucket, err := s.getBucket(srcDir)
	if err != nil {
		return err
	}
	srcObjectDirKey, err := s.getObject(srcDir)
	if err != nil {
		return err
	}
	dstBucket, err := s.getBucket(dstDir)
	if err != nil {
		return err
	}

	dstObjectDirKey, err := s.getObject(dstDir)
	if err != nil {
		return err
	}
	listObjectsInput := &s3.ListObjectsInput{
		Bucket: &srcBucket,
		Prefix: &srcObjectDirKey,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.ListObjectsRequest(listObjectsInput)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	srcObjects, err := s.Client.ListObjects(listObjectsInput)
	if err != nil {
		return err
	}
	srcObjectsPrefix := comm.ToDirPath(*srcObjects.Prefix)
	for _, srcObject := range srcObjects.Contents {
		srcObjectSuffix := strings.TrimPrefix(*srcObject.Key, srcObjectsPrefix)
		if srcObjectSuffix == *srcObject.Key {
			continue
		}
		srcObjectKey := fmt.Sprintf("%s/%s", srcBucket, *srcObject.Key)
		dstObjectKey := fmt.Sprintf("%s%s", dstObjectDirKey, srcObjectSuffix)
		input := &s3.CopyObjectInput{
			Bucket:     &dstBucket,
			CopySource: &srcObjectKey,
			Key:        &dstObjectKey,
		}

		if s.Cfg.Debug {
			req, _ := s.Client.CopyObjectRequest(input)
			urlStr, err := req.Presign(15 * time.Minute)
			if err != nil {
				fmt.Printf("debug req presign err: %v\n", err)
			} else {
				fmt.Printf("debug req presign url string: [%s] \n", urlStr)
			}
		}

		result, err := s.Client.CopyObject(input)
		if err != nil {
			return err
		}
		if s.Cfg.Debug {
			fmt.Printf("DeleteObject result = %+v", result)
		}
	}
	return nil
}

func (s *MethodBackendS3) CopyFromLocalDir(srcDirLocal string, dstDir string) error {
	if !s.isValidSchema(dstDir) {
		return comm.ErrTypeInvalidSchema
	}
	srcDirLocal = comm.ToDirPath(srcDirLocal)
	dstDir = comm.ToDirPath(dstDir)
	dstBucket, err := s.getBucket(dstDir)
	if err != nil {
		return err
	}
	dstObjectDirKey, err := s.getObject(dstDir)
	if err != nil {
		return err
	}

	localDirItems, err := comm.FilePathWalkDir(srcDirLocal, true)
	if err != nil {
		return err
	}
	for _, localDirItem := range localDirItems {
		dstObjectKey := fmt.Sprintf("%s%s", dstObjectDirKey, strings.TrimPrefix(localDirItem, srcDirLocal))
		dst := fmt.Sprintf("S3://%s/%s", dstBucket, dstObjectKey)
		err = s.StoreFile(localDirItem, dst, 0644)
		if err != nil {
			return err
		}
	}
	return nil
}

// TODO srcDir better have a trailing SLASH
func (s *MethodBackendS3) CopyFromRemoteDir(srcDir string, dstDirLocal string) error {
	if !s.isValidSchema(srcDir) {
		return comm.ErrTypeInvalidSchema
	}
	bucket, err := s.getBucket(srcDir)
	if err != nil {
		return err
	}
	objectDirKey, err := s.getObject(srcDir)
	if err != nil {
		return err
	}
	listObjectsInput := &s3.ListObjectsInput{
		Bucket: &bucket,
		Prefix: &objectDirKey,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.ListObjectsRequest(listObjectsInput)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	srcObjects, err := s.Client.ListObjects(listObjectsInput)
	if err != nil {
		return err
	}
	prefix := comm.ToDirPath(*srcObjects.Prefix)
	err = os.MkdirAll(dstDirLocal, 0755)
	if err != nil {
		return err
	}
	for _, object := range srcObjects.Contents {
		srcObjectKey := fmt.Sprintf("%s/%s", bucket, *object.Key)
		dstPathSuffix := strings.TrimPrefix(*object.Key, prefix)
		dstFullPath := filepath.Join(dstDirLocal, dstPathSuffix)
		// if path end with "/", mkdir
		if strings.HasSuffix(srcObjectKey, comm.SLASH) {
			err = os.MkdirAll(dstFullPath, 0755)
			if err != nil {
				return err
			}
			continue
		}
		slashIndex := strings.LastIndex(dstPathSuffix, comm.SLASH)
		// if suffix does not contain "/", just get file
		if slashIndex == -1 {
			err = s.GetFile(fmt.Sprintf("S3://%s", srcObjectKey), dstFullPath, 0644)
			if err != nil {
				return err
			}
			continue
		}
		// if suffix contains "/", mkdir parent dir and get file
		err = os.MkdirAll(filepath.Join(dstDirLocal, dstPathSuffix[0:slashIndex]), 0755)
		if err != nil {
			return err
		}
		err = s.GetFile(fmt.Sprintf("S3://%s", srcObjectKey), dstFullPath, 0644)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *MethodBackendS3) MoveDir(srcDir string, dstDir string) error {
	err := s.CopyDir(srcDir, dstDir)
	if err != nil {
		return err
	}
	return s.DeleteDir(srcDir, true)
}

func (s *MethodBackendS3) MoveFromLocalDir(srcDirLocal string, dstDir string) error {
	err := s.CopyFromLocalDir(srcDirLocal, dstDir)
	if err != nil {
		return err
	}
	err = os.RemoveAll(srcDirLocal)
	if err != nil {
		return err
	}
	return nil
}

func (s *MethodBackendS3) MoveFromRemoteDir(srcDir string, dstDirLocal string) error {
	err := s.CopyFromRemoteDir(srcDir, dstDirLocal)
	if err != nil {
		return err
	}
	err = s.DeleteDir(srcDir, true)
	return err
}

// 对S3来说，无需创建目录
func (s *MethodBackendS3) Mkdir(dstDir string) error {
	return nil
}

func (s *MethodBackendS3) ListDirFilesAll(dstDir string) ([]string, error) {
	if !s.isValidSchema(dstDir) {
		return nil, comm.ErrTypeInvalidSchema
	}
	bucket, err := s.getBucket(dstDir)
	if err != nil {
		return nil, err
	}
	objectDirKey, err := s.getObject(dstDir)
	if err != nil {
		return nil, err
	}
	listObjectsInput := &s3.ListObjectsInput{
		Bucket: &bucket,
		Prefix: &objectDirKey,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.ListObjectsRequest(listObjectsInput)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	objects, err := s.Client.ListObjects(listObjectsInput)
	if err != nil {
		return nil, err
	}
	objectNames := make([]string, 0)
	for _, object := range objects.Contents {
		if !strings.HasSuffix(*object.Key, comm.SLASH) {
			objectNames = append(objectNames, bucket+comm.SLASH+*object.Key)
		}
	}
	return objectNames, nil
}

func (s *MethodBackendS3) ListDirItems(dstDir string) ([]string, error) {
	if !s.isValidSchema(dstDir) {
		return nil, comm.ErrTypeInvalidSchema
	}
	bucket, err := s.getBucket(dstDir)
	if err != nil {
		return nil, err
	}
	objectDirKey, err := s.getObject(dstDir)
	if err != nil {
		return nil, err
	}
	listObjectsInput := &s3.ListObjectsInput{
		Bucket: &bucket,
		Prefix: &objectDirKey,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.ListObjectsRequest(listObjectsInput)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	objects, err := s.Client.ListObjects(listObjectsInput)
	if err != nil {
		return nil, err
	}
	prefix := comm.ToDirPath(*objects.Prefix)
	distinctItemNames := make(map[string]bool)
	objectNames := make([]string, 0)
	for _, object := range objects.Contents {
		objectSuffix := strings.TrimPrefix(*object.Key, prefix)
		objectSuffixParts := strings.Split(objectSuffix, comm.SLASH)
		if objectSuffix == "" {
			continue
		}
		if len(objectSuffixParts) == 1 {
			distinctItemNames[objectSuffixParts[0]] = true
			continue
		} else {
			distinctItemNames[objectSuffixParts[0]+"/"] = true
			continue
		}
	}
	for key, _ := range distinctItemNames {
		objectNames = append(objectNames, key)
	}
	sort.Strings(objectNames)
	return objectNames, nil
}

func (s *MethodBackendS3) ListDirItemsFileInfo(dstDir string) ([]comm.FileInfo, error) {
	if !s.isValidSchema(dstDir) {
		return nil, comm.ErrTypeInvalidSchema
	}
	bucket, err := s.getBucket(dstDir)
	if err != nil {
		return nil, err
	}
	objectDirKey, err := s.getObject(dstDir)
	if err != nil {
		return nil, err
	}
	listObjectsInput := &s3.ListObjectsInput{
		Bucket: &bucket,
		Prefix: &objectDirKey,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.ListObjectsRequest(listObjectsInput)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	objects, err := s.Client.ListObjects(listObjectsInput)
	if err != nil {
		return nil, err
	}
	prefix := comm.ToDirPath(*objects.Prefix)
	objectNames := make([]comm.FileInfo, 0)
	for _, object := range objects.Contents {
		objectSuffix := strings.TrimPrefix(*object.Key, prefix)
		if objectSuffix == "" {
			continue
		}
		objectSuffixParts := strings.Split(objectSuffix, comm.SLASH)
		if len(objectSuffixParts) == 1 {
			objectNames = append(objectNames, comm.FileInfo{
				Name:     objectSuffixParts[0],
				ModeTime: *object.LastModified,
				Size:     *object.Size,
			})
		}
	}
	return objectNames, nil
}

func (s *MethodBackendS3) DeleteDir(dstDir string, force bool) error {
	if !s.isValidSchema(dstDir) {
		return comm.ErrTypeInvalidSchema
	}
	dstDir = comm.ToDirPath(dstDir)
	bucket, err := s.getBucket(dstDir)
	if err != nil {
		return err
	}
	objectDirKey, err := s.getObject(dstDir)
	if err != nil {
		return err
	}
	listObjectsInput := &s3.ListObjectsInput{
		Bucket: &bucket,
		Prefix: &objectDirKey,
	}

	if s.Cfg.Debug {
		req, _ := s.Client.ListObjectsRequest(listObjectsInput)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	objects, err := s.Client.ListObjects(listObjectsInput)
	if err != nil {
		return err
	}

	if len(objects.Contents) == 0 {
		return nil
	}

	deleteObjects := make([]*s3.ObjectIdentifier, 0)
	for _, object := range objects.Contents {
		deleteObjects = append(deleteObjects, &s3.ObjectIdentifier{
			Key: object.Key,
		})
	}

	deleteObjectsInput := &s3.DeleteObjectsInput{
		Bucket: &bucket,
		Delete: &s3.Delete{
			Objects: deleteObjects,
		},
	}

	if s.Cfg.Debug {
		req, _ := s.Client.DeleteObjectsRequest(deleteObjectsInput)
		urlStr, err := req.Presign(15 * time.Minute)
		if err != nil {
			fmt.Printf("debug req presign err: %v\n", err)
		} else {
			fmt.Printf("debug req presign url string: [%s] \n", urlStr)
		}
	}

	result, err := s.Client.DeleteObjects(deleteObjectsInput)
	if err != nil {
		return err
	}
	if s.Cfg.Debug {
		fmt.Printf("DeleteObject result = %+v", result)
	}
	return nil
}

// internal function
func (s *MethodBackendS3) isValidSchema(resource string) bool {
	schema, err := comm.GetSchema(resource)
	if err != nil {
		return false
	}

	return strings.ToUpper(schema) == comm.SCHEMA_TYPE_S3
}

func (s *MethodBackendS3) isFileExist(localFile string) bool {
	_, err := os.Stat(localFile)
	if err == nil {
		return true
	}

	return false
}

func (s *MethodBackendS3) getBucket(resource string) (string, error) {
	f, err := comm.GetSchemaFile(resource)
	if err != nil {
		return "", nil
	}

	parts := strings.Split(f, "/")
	if len(parts) < 2 {
		return "", comm.ErrGetS3Bucket
	}

	return parts[0], nil
}

func (s *MethodBackendS3) getObject(resource string) (string, error) {
	f, err := comm.GetSchemaFile(resource)
	if err != nil {
		return "", nil
	}

	parts := strings.SplitN(f, "/", 2)
	if len(parts) < 2 {
		return "", comm.ErrGetS3Bucket
	}
	return parts[1], nil
}

func (s *MethodBackendS3) autoCreateBucket(bucket string) error {
	input := &s3.CreateBucketInput{
		Bucket: &bucket,
	}

	result, err := s.Client.CreateBucket(input)
	if err != nil {
		return nil
	}

	if s.Cfg.Debug {
		fmt.Printf("CreateBucket result = %+v", result)
	}
	return nil
}

func (s *MethodBackendS3) GenerateFileUrl(dst string) (string, error) {
	bucket, err := s.getBucket(dst)
	if err != nil {
		return "", err
	}

	key, err := s.getObject(dst)
	if err != nil {
		return "", err
	}

	req, _ := s.Client.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})

	urlStr, err := req.Presign(7 * 24 * time.Hour)
	if err != nil {
		return "", err
	}

	return urlStr, nil
}
