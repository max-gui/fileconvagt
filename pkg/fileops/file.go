package fileops

import (
	"bytes"
	"context"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/golang/snappy"
	"github.com/max-gui/fileconvagt/pkg/convertops"
	"github.com/max-gui/fileconvagt/pkg/filesets"
	"github.com/max-gui/logagent/pkg/logagent"
	"github.com/max-gui/redisagent/pkg/cacheops"
)

func Write(configFilePath string, fileName string, content string, c context.Context) error {

	log := logagent.RecreateWith(c)
	dirPath := configFilePath + "/"
	var err error
	if _, err = os.Stat(dirPath); os.IsNotExist(err) {
		err = os.Mkdir(dirPath, 0777)
		if err != nil {
			log.Printf("make dir error: %v\n", err)
			return err
		}
	}

	filePath := configFilePath + "/" + fileName
	// _, err := os.Stat(filePath) //os.Stat获取文件信息
	var f *os.File
	// var err error
	if checkFileExist(filePath) {
		f, err = os.OpenFile(filePath, os.O_TRUNC|os.O_WRONLY, 0644) //打开文件
		if err != nil {
			fmt.Println("file open fail", err)
			return err
		}
	} else {
		f, err = os.Create(filePath)
		if err != nil {
			log.Panic(err)
			return err
		}
	}

	defer f.Close()
	_, err = f.WriteString(content)
	if err != nil {
		log.Panic(err)
		return err
	}

	return nil

}

func checkFileExist(fileName string) bool {
	_, err := os.Stat(fileName)
	return !os.IsNotExist(err)
}

func Read(filePath string) (string, error) {
	b, err := os.ReadFile(filePath)

	if err != nil {
		return "", err
	} else {
		return string(b), err
	}
}

func ReadFrom(file io.Reader, c context.Context) (string, error) {
	b, err := io.ReadAll(file) //.ReadFile(filePath)
	log := logagent.RecreateWith(c)
	if err != nil {

		log.Panic(err.Error())
		return "", err
	}
	str := string(b)
	return str, err
}

func Writeover(filepath string, content string, c context.Context) {
	log := logagent.RecreateWith(c)
	pos := strings.LastIndex(filepath, "/")
	dirPath := filepath[:pos+1]
	err := os.MkdirAll(dirPath, os.ModePerm)
	if err != nil {
		log.Panic(err)
	}
	// var err error
	// if _, err = os.Stat(dirPath); os..IsNotExist(err) {
	// 	err = os.Mkdir(dirPath, 0777)
	// 	if err != nil {
	// 		log.Panic(err)
	// 	}
	// }

	var f *os.File
	f, err = os.Create(filepath)
	if err != nil {
		log.Panic(err)
	}

	defer f.Close()
	err = f.Truncate(0)
	if err != nil {
		log.Panic(err)
	}
	_, err = fmt.Fprintf(f, "%s", content)

	if err != nil {
		log.Panic(err)
	}
}

func WriteToPathWithFilename(path string, configFileContent map[string]interface{}, filenameenv string, c context.Context) (string, error) {
	lastIndex := strings.LastIndex(path, "/")
	log := logagent.RecreateWith(c)
	configFilePath := path[0:lastIndex]
	// fileName := path[lastIndex+1:]

	// dotIndex := strings.LastIndex(fileName, ".")
	// var filenamestr = fileName[0:dotIndex] + "-" + env + ".yml"
	// var filenamestr = "application-" + env + ".yml"

	str, err := Read(configFilePath + string(os.PathSeparator) + filenameenv)
	log.Print(filenameenv)
	var writeContent string

	if err != nil {

		writeContent = convertops.ConvertStrMapToYaml(&configFileContent, c)
	} else {
		m := convertops.ConvertYamlToMap(str, c)
		// if _, ok := m["af-arch"]; ok {
		// 	m["af-arch"].(map[interface{}]interface{})["resource"] = configFileContent["af-arch"].(map[string]interface{})["resource"]
		// } else {
		// 	m["af-arch"] = configFileContent["af-arch"]
		// }
		m["af-arch"] = configFileContent["af-arch"]

		writeContent = convertops.ConvertMapToYaml(&m, c)
	}

	err = Write(configFilePath, filenameenv, writeContent, c)

	return writeContent, err
}

func WriteToPath(path, filename string, configFileContent map[string]interface{}, env string, c context.Context) (string, error) {
	lastIndex := strings.LastIndex(path, "/")
	log := logagent.RecreateWith(c)
	configFilePath := path[0:lastIndex]
	// fileName := path[lastIndex+1:]

	// dotIndex := strings.LastIndex(fileName, ".")
	// var filenamestr = fileName[0:dotIndex] + "-" + env + ".yml"
	// var filenamestr = "application-" + env + ".yml"

	str, err := Read(configFilePath + string(os.PathSeparator) + filename)
	log.Print(filename)
	var writeContent string

	if err != nil {

		writeContent = convertops.ConvertStrMapToYaml(&configFileContent, c)
	} else {
		m := convertops.ConvertYamlToMap(str, c)
		// if _, ok := m["af-arch"]; ok {
		// 	m["af-arch"].(map[interface{}]interface{})["resource"] = configFileContent["af-arch"].(map[string]interface{})["resource"]
		// } else {
		// 	m["af-arch"] = configFileContent["af-arch"]
		// }
		m["af-arch"] = configFileContent["af-arch"]

		writeContent = convertops.ConvertMapToYaml(&m, c)
	}

	err = Write(configFilePath, filename, writeContent, c)

	return writeContent, err
}

func WriteToRepoInter(writeContent, repo, filename, appname string, getPath func() string, c context.Context) (string, error) {

	log := logagent.RecreateWith(c)
	// rediscli := redisops.Pool().Get()

	// defer rediscli.Close()

	// configFilePath := path
	// var filenamestr = "application-" + env + ".yml"

	log.Print(filename)

	// writeContent := convertops.ConvertStrMapToYaml(&configFileContent, c)

	// err := Write(configFilePath, filenamestr, writeContent)
	//FIXME: write config to nexus repo
	// bodystring, filename, team, appname string)
	WriteToNexusInter(writeContent, repo, filename, getPath, c)
	// _, err := rediscli.Do("HSET", "confrepo-"+appname, filename, writeContent)
	// if err != nil {
	// 	log.Error(err)
	// 	log.Error("redis set error")
	// }
	// rediscli.Do("EXPIRE", "confrepo-"+appname, 60*10)
	prefix := "confrepo-" + appname
	kvmap := cacheops.GetKVMap()
	kvmap.SetkWithPrefixDuration(prefix, filename, writeContent, 10*60, c)
	// if ok, rediscli := redisops.Health(c); ok {
	// 	_, err := rediscli.Pipelined(c, func(pipe redis.Pipeliner) error {
	// 		pipe.HSet(c, "confrepo-"+appname, filename, writeContent)
	// 		pipe.Expire(c, "confrepo-"+appname, 10*time.Minute)
	// 		return nil
	// 	})
	// 	if err != nil {
	// 		log.Error(err)
	// 		log.Error("redis set error")
	// 	}
	// }
	return writeContent, nil
}

func WriteToRepo(path, filename, team, appname, writeContent string, envdc, version, region string, c context.Context) (string, error) {

	log := logagent.RecreateWith(c)
	// rediscli := redisops.Pool().Get()

	// defer rediscli.Close()

	// configFilePath := path
	// var filenamestr = "application-" + env + ".yml"

	log.Print(filename)

	// writeContent := convertops.ConvertStrMapToYaml(&configFileContent, c)

	// err := Write(configFilePath, filenamestr, writeContent)
	//FIXME: write config to nexus repo
	// bodystring, filename, team, appname string)
	WriteToNexus(writeContent, filename, team, appname, envdc, version, region, c)
	// _, err := rediscli.Do("HSET", "confrepo-"+appname, filename, writeContent)
	// if err != nil {
	// 	log.Error(err)
	// 	log.Error("redis set error")
	// }
	// rediscli.Do("EXPIRE", "confrepo-"+appname, 60*10)
	kvmap := cacheops.GetKVMap()
	prefix := "confrepo-" + appname
	kvmap.SetkWithPrefixDuration(prefix, filename, writeContent, 10*60, c)
	// if ok, rediscli := redisops.Health(c); ok {

	// 	_, err := rediscli.Pipelined(c, func(pipe redis.Pipeliner) error {
	// 		pipe.HSet(c, "confrepo-"+appname, filename, writeContent)
	// 		pipe.Expire(c, "confrepo-"+appname, 10*time.Minute)
	// 		return nil
	// 	})
	// 	if err != nil {
	// 		log.Error(err)
	// 		log.Error("redis set error")
	// 	}
	// }

	return writeContent, nil
}

func GetIaCRepoPath(team, name, version string, c context.Context) string {
	return "/IaC/" + team + "/" + name + "/" + version + "/"
}

func GetFromRepoInter(repo, appname, filename string, getPath func() string, c context.Context) (string, error) {
	log := logagent.RecreateWith(c)

	// rediscli := redisops.Pool().Get()
	// defer rediscli.Close()
	// value, err := redis.String(rediscli.Do("HGET", "confrepo-"+appname, filename))
	var err error
	var value string
	// redishealth, rediscli := redisops.Health(c)
	prefix := "confrepo-" + appname
	kvmap := cacheops.GetKVMap()

	// key := "confrepo-" + appname
	// if redishealth {
	// 	value, err = rediscli.HGet(c, key, filename).Result()
	// } else {
	// 	err = fmt.Errorf("redis connection is not healthy")
	// }
	fullpath := repo + getPath() + filename
	if val, _, ok, _, _ := kvmap.ReadkWithPrefixType(prefix, filename, c); ok {
		value = val.(string)
		log.Print("get from redis")
		return value, nil
	}

	//get from nexus repo
	// if err != nil || value == "" {
	log.Info("get from repo")
	url := *filesets.Nexusurl + "/repository/" + fullpath
	log.Info("url: " + url)
	username := *filesets.Nexususr
	password := *filesets.Nexuspass

	// Create a HTTP client with basic authentication
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Error("Failed to create HTTP request:", err)
		return "", err
	}
	req.SetBasicAuth(username, password)

	// Perform the HTTP request
	resp, err := client.Do(req)
	if err != nil {
		log.Error("Failed to do HTTP request:", err)
		return "", err
		// os.Exit(1)
	}
	defer resp.Body.Close()

	resbody, err := io.ReadAll(resp.Body)

	value = string(resbody)
	if err != nil || resp.StatusCode != 200 {
		log.Error("consolver gen :" + value)
		return "", fmt.Errorf("not found: %v", resp.StatusCode)
	}
	// Print the response status code and body
	log.Info("Response Status Code:", resp.StatusCode)
	// log.Debug("Response Body:", value)
	// _, err = rediscli.Do("HSET", "confrepo-"+appname, filename, value)
	// if err != nil {
	// 	log.Error("redis set error")
	// }
	// 	if redishealth {
	// 		err = rediscli.HSet(c, key, filename, value).Err()
	// 		if err != nil {
	// 			log.Error("redis set error")
	// 		}
	// 	}

	// 	// rediscli.Do("EXPIRE", "confrepo-"+appname, 60*10)

	// 	// return string(resbody)
	// } else {
	// 	log.Print("get from redis")
	// }

	// _, err = rediscli.Do("EXPIRE", "confsolver-"+appname, 60*10)
	// if redishealth {
	// 	err = rediscli.Expire(c, key, 10*time.Minute).Err()
	// 	if err != nil {
	// 		log.Error("redis expire error")
	// 	}
	// }

	// if len(value) < 1 {
	// 	err = fmt.Errorf("%s is empty", fullpath)
	// }

	return value, err
}

func GetFromRepo(team, appname, envdc, version, region, filename string, c context.Context) (string, error) {
	return GetFromRepoInter("fls-aflm", appname, filename, func() string {
		return GetRepoPath(team, appname, envdc, version, region)
	}, c)
}

func GetRepoPath(team, appname, envdc, version, region string) string {
	return "/consolver/" + team + "/" + appname + "/" + version + "/" + envdc + "/" + region + "/"
}

type RepoName string

const (
	FLS_AFLM RepoName = "fls-aflm" // replace with actual repo name
)

// type NexusWriterInfo struct {
// 	Repo      string
// 	FilePath  string
// 	FileInfos []NexusFileInfo
// }

type NexusFileInfo struct {
	Content  []byte
	FileName string
	MD5      string
}

func GetDownLoadUrl(repoName RepoName, path string) string {
	// https://af-nexus-cqb-stg.paic.com.cn/repository/fls-aflm/dist/apps/test/3.821.64e3212/archagent.64e3211.tar.gz,
	downUrl := fmt.Sprintf("%s/repository/%s/%s",
		strings.TrimRight(*filesets.Nexusurl, "/"),
		string(repoName), strings.TrimLeft(path, "/"))
	u, _ := url.Parse(downUrl)
	u.User = url.UserPassword(filesets.NexusRoUsr, filesets.NexusRoPass)
	clientDownloadURL := u.String()
	return clientDownloadURL
}

func WriteSomeToNexus(repoName RepoName, filePath string, fileInfos []NexusFileInfo, c context.Context) error {

	log := logagent.RecreateWith(c)

	if len(fileInfos) == 0 {
		return fmt.Errorf("no files to write")
	}

	// 1. 构建 multipart 表单
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 填写公共目录字段（确保以 / 开头）
	fpath := "/" + strings.TrimPrefix(filePath, "/")
	if err := writer.WriteField("raw.directory", fpath); err != nil {
		log.Panic("Failed to WriteField raw.directory:", err)
	}

	// 2. 循环写入多个文件：raw.asset1, raw.asset2, raw.asset3 ...（注意索引从 1 开始）
	for i, f := range fileInfos {
		idx := i + 1
		filenameField := fmt.Sprintf("raw.asset%d.filename", idx)
		assetField := fmt.Sprintf("raw.asset%d", idx)

		if err := writer.WriteField(filenameField, f.FileName); err != nil {
			return fmt.Errorf("Failed to WriteField %s: %v", filenameField, err)
			// log.Panicf("Failed to WriteField %s: %v", filenameField, err)
		}

		filePart, err := writer.CreateFormFile(assetField, f.FileName)
		if err != nil {
			return fmt.Errorf("Failed to CreateFormFile %s: %v", assetField, err)
			// log.Panicf("Failed to CreateFormFile %s: %v", assetField, err)
		}

		if _, err := io.Copy(filePart, bytes.NewReader(f.Content)); err != nil {
			return fmt.Errorf("Failed to copy io for %s: %v", f.FileName, err)
			// log.Panicf("Failed to copy io for %s: %v", f.FileName, err)
		}
	}

	// 必须先 Close() 写入结束 boundary，再创建 Request
	if err := writer.Close(); err != nil {
		return fmt.Errorf("Failed to close writer: %v", err)
		// log.Panic("Failed to close writer:", err)
	}

	// 3. 创建 HTTP 请求（直接传入 body，标准库会自动设置 ContentLength 和 GetBody）
	targetURL := strings.TrimRight(*filesets.Nexusurl, "/") + "/service/rest/v1/components?repository=" + string(repoName)
	req, err := http.NewRequestWithContext(c, http.MethodPost, targetURL, body)
	if err != nil {
		return fmt.Errorf("Failed to create HTTP request: %v", err)
	}

	req.SetBasicAuth(*filesets.Nexususr, *filesets.Nexuspass)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// 4. 发送请求并检查状态码
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("Failed to do HTTP request: %v", err)
	}
	defer resp.Body.Close()
	isSuccess := resp.StatusCode == http.StatusNoContent ||
		resp.StatusCode == http.StatusOK ||
		resp.StatusCode == http.StatusCreated

	if !isSuccess {
		respBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Nexus upload failed, status: %s, body: %s", resp.Status, string(respBytes))
	} else {
		log.Info("Nexus upload succeeded")
		// if remoteResult, err := VerifyNexusFilesMD5(repoName, filePath, fileInfos, c); err != nil {
		// 	return nil, fmt.Errorf("Failed to verify Nexus files MD5: %v", err)
		// } else {
		// 	log.Info("Nexus files MD5 verified successfully")
		// 	return remoteResult, nil
		// }
		return nil
	}
}

// DeleteFromNexus 删除 Nexus 仓库中指定目录路径（group）下的所有资产，并返回实际删除的资产路径列表
func DeleteFromNexus(repoName RepoName, filePath string, c context.Context) ([]string, error) {
	log := logagent.RecreateWith(c)

	cleanGroup := "/" + strings.Trim(filePath, "/")
	if cleanGroup == "/" {
		return nil, fmt.Errorf("refuse to delete root path '/' in repo %s", repoName)
	}

	// 1. 查询该 group 目录下的全量资产（内置 continuationToken 自动翻页）
	items, err := SearchNexusAssets(c, SearchAssetsParams{
		Repository: string(repoName),
		Group:      cleanGroup,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to search nexus assets in group %s: %w", cleanGroup, err)
	}

	if len(items) == 0 {
		log.Infof("Nexus group already empty or absent, skip delete: repo=%s, group=%s", repoName, cleanGroup)
		return []string{}, nil
	}

	// 2. 循环调用 DELETE /service/rest/v1/assets/{id} 删除全部资产，并收集已删除路径
	baseURL := strings.TrimRight(*filesets.Nexusurl, "/")
	deletedFiles := make([]string, 0, len(items))

	for _, item := range items {
		if item.ID == "" {
			continue
		}
		delURL := fmt.Sprintf("%s/service/rest/v1/assets/%s", baseURL, url.PathEscape(item.ID))
		req, reqErr := http.NewRequestWithContext(c, http.MethodDelete, delURL, nil)
		if reqErr != nil {
			return deletedFiles, fmt.Errorf("failed to create nexus delete request for %s: %w", item.Path, reqErr)
		}
		req.SetBasicAuth(*filesets.Nexususr, *filesets.Nexuspass)

		resp, doErr := http.DefaultClient.Do(req)
		if doErr != nil {
			return deletedFiles, fmt.Errorf("failed to do nexus delete request for %s: %w", item.Path, doErr)
		}
		respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()

		if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
			return deletedFiles, fmt.Errorf("nexus delete asset %s (id=%s) failed, status: %s, body: %s",
				item.Path, item.ID, resp.Status, strings.TrimSpace(string(respBytes)))
		}
		deletedFiles = append(deletedFiles, item.Path)
		log.Infof("Nexus asset deleted: repo=%s, path=%s, id=%s", repoName, item.Path, item.ID)
	}

	return deletedFiles, nil
}

// VerifyNexusFilesMD5 批量校验 fileInfos 中所有设置了 MD5 的文件是否与 Nexus 一致
func VerifyNexusFilesMD5(repoName RepoName, filePath string, fileInfos []NexusFileInfo, c context.Context) (map[string]NexusAssetInfo, error) {
	log := logagent.RecreateWith(c)
	filePathMap := make(map[string]string)
	fileMD5Map := make(map[string]string)
	for _, f := range fileInfos {
		expectedMD5 := strings.TrimSpace(f.MD5)
		if expectedMD5 == "" {
			continue
		}
		var assetPath = filePath + "/" + f.FileName
		filePathMap[f.FileName] = assetPath
		fileMD5Map[f.FileName] = expectedMD5
	}

	remoteResult, err := FetchNexusFileMD5(repoName, filePath, filePathMap, c)
	if err != nil {
		return nil, fmt.Errorf("verify md5 for %s failed: %w", filePath, err)
	}

	for filename, expectedMD5 := range fileMD5Map {
		expectedMD5 = strings.TrimSpace(expectedMD5)
		if expectedMD5 == "" {
			continue
		}
		assetInfo, ok := remoteResult[filename]
		if !ok {
			return nil, fmt.Errorf("no remote md5 found for %s", filename)
		}
		remoteMD5Value := strings.TrimSpace(assetInfo.Checksum.MD5)
		if !strings.EqualFold(expectedMD5, remoteMD5Value) {
			return nil, fmt.Errorf("md5 mismatch for %s: expected %s, got %s from nexus", filename, expectedMD5, remoteMD5Value)
		}
		log.Infof("MD5 verified for %s: %s", filename, remoteMD5Value)
	}
	return remoteResult, nil
}

func FetchNexusFileMD5(repoName RepoName, filePath string, filePathMap map[string]string, c context.Context) (map[string]NexusAssetInfo, error) {

	assetsMap, err := FetchNexusAssetInfo(repoName, filePath, "", c)
	if err != nil {
		return nil, err
	}

	if len(assetsMap) == 0 {
		return nil, fmt.Errorf("no assets found for %s/ in repo %s", filePath, repoName)
	}

	md5Map := make(map[string]NexusAssetInfo)

	for filename, assetPath := range filePathMap {
		assetPath = strings.TrimPrefix(assetPath, "/")
		if asset, ok := assetsMap[assetPath]; ok {
			md5Map[filename] = asset
		} else {
			md5Map[filename] = NexusAssetInfo{}
		}
	}
	// 取第一个资产的 MD5
	return md5Map, nil
}

// NexusAssetInfo 对应 Nexus Search Assets API 返回的单个资产结构
type NexusAssetInfo struct {
	ID           string `json:"id"`
	DownloadURL  string `json:"downloadUrl"`
	Path         string `json:"path"`
	Repository   string `json:"repository"`
	Format       string `json:"format"`
	ContentType  string `json:"contentType"`
	LastModified string `json:"lastModified"`
	Checksum     struct {
		SHA1   string `json:"sha1"`
		SHA256 string `json:"sha256"`
		SHA512 string `json:"sha512"`
		MD5    string `json:"md5"`
	} `json:"checksum"`
}

// FetchNexusAssetInfo 查询 Nexus 仓库中指定目录和文件名的完整资产信息
func FetchNexusAssetInfo(repoName RepoName, filePath, fileName string, c context.Context) (map[string]NexusAssetInfo, error) {
	baseURL := strings.TrimRight(*filesets.Nexusurl, "/")
	group := "/" + strings.Trim(filePath, "/")
	assetsMap := make(map[string]NexusAssetInfo)
	// 构造 /service/rest/v1/search/assets?repository=xxx&group=/xxx&name=xxx
	q := url.Values{}
	q.Set("repository", string(repoName))
	q.Set("group", group)
	q.Set("name", fileName)

	searchURL := fmt.Sprintf("%s/service/rest/v1/search/assets?%s", baseURL, q.Encode())
	// /service/rest/v1/search/assets?repository=fls-aflm&group=/dist/apps/arch-spells/3.821.64e3211
	log.Printf("Fetching Nexus asset info from URL: %s", searchURL)
	req, err := http.NewRequestWithContext(c, http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(*filesets.Nexususr, *filesets.Nexuspass)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GET %s returned status %d: %s", searchURL, resp.StatusCode, string(b))
	}

	var result struct {
		Items []NexusAssetInfo `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode nexus search response failed: %w", err)
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("asset not found in nexus: repo=%s, group=%s, name=%s", repoName, group, fileName)
	}

	for _, item := range result.Items {
		assetsMap[item.Path] = item
	}
	return assetsMap, nil
}

// SearchAssetsParams 通用查询参数
type SearchAssetsParams struct {
	Repository string
	Group      string // 支持精确路径或通配符，如 "/dist/apps/arch-spells/*"
	Name       string // 支持通配符，如 "*.tar.gz"
	Q          string // 关键字搜索
	Sort       string // "group", "name", "version", "repository"
	Direction  string // "asc" 或 "desc"
}

// SearchNexusAssets 底层通用查询接口（自动处理 continuationToken 翻页，返回全量匹配的资产）
func SearchNexusAssets(ctx context.Context, params SearchAssetsParams) ([]NexusAssetInfo, error) {
	baseURL := strings.TrimRight(*filesets.Nexusurl, "/")
	var allItems []NexusAssetInfo
	token := ""

	for {
		q := url.Values{}
		if params.Repository != "" {
			q.Set("repository", params.Repository)
		}
		if params.Group != "" {
			q.Set("group", params.Group)
		}
		if params.Name != "" {
			q.Set("name", params.Name)
		}
		if params.Q != "" {
			q.Set("q", params.Q)
		}
		if params.Sort != "" {
			q.Set("sort", params.Sort)
		}
		if params.Direction != "" {
			q.Set("direction", params.Direction)
		}
		if token != "" {
			q.Set("continuationToken", token)
		}

		searchURL := fmt.Sprintf("%s/service/rest/v1/search/assets?%s", baseURL, q.Encode())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
		if err != nil {
			return nil, err
		}
		req.SetBasicAuth(*filesets.Nexususr, *filesets.Nexuspass)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return nil, fmt.Errorf("nexus search failed (%d): %s", resp.StatusCode, string(b))
		}

		var result struct {
			Items             []NexusAssetInfo `json:"items"`
			ContinuationToken *string          `json:"continuationToken"`
		}
		err = json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("decode nexus response failed: %w", err)
		}

		allItems = append(allItems, result.Items...)

		if result.ContinuationToken == nil || *result.ContinuationToken == "" {
			break
		}
		token = *result.ContinuationToken
	}

	return allItems, nil
}

func WriteToNexusInter(bodystring, repo, filename string, getPath func() string, c context.Context) {
	// Open the file to be uploaded
	// file, err := os.Open("1.txt")
	// if err != nil {
	// 	panic(err)
	// }
	// defer file.Close()

	log := logagent.RecreateWith(c)
	// Create a new HTTP request
	req, err := http.NewRequest("POST", *filesets.Nexusurl+"/service/rest/v1/components?repository="+repo, nil)
	if err != nil {
		log.Panic("Failed to create HTTP request:", err)
	}

	// Set basic authentication header
	req.SetBasicAuth(*filesets.Nexususr, *filesets.Nexuspass)

	// Create a multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	fpath := getPath()
	// Add the directory field to the form
	err = writer.WriteField("raw.directory", fpath)
	if err != nil {
		log.Panic("Failed to WriteField raw.directory:", err)
		// panic(err)
	}

	err = writer.WriteField("raw.asset1.filename", filename)
	if err != nil {
		log.Panic("Failed to WriteField raw.asset1.filename:", err)
		// panic(err)
	}

	// Create a file part for the file field
	filePart, err := writer.CreateFormFile("raw.asset1", filename)
	if err != nil {
		log.Panic("Failed to CreateFormFile raw.asset1:", err)
	}
	// filePart.Write(bodybytes)
	// Copy the file content to the file part
	stringreader := strings.NewReader(bodystring)
	_, err = io.Copy(filePart, stringreader)
	if err != nil {
		log.Panic("Failed to copy io:", err)
	}

	// Close the multipart writer to finalize the form data
	err = writer.Close()
	if err != nil {
		log.Panic("Failed to close writer:", err)
		// panic(err)
	}

	// Set the request body as the form data
	req.Body = io.NopCloser(body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Create an HTTP client and make the request
	client := http.DefaultClient
	resp, err := client.Do(req)
	if err != nil || (resp.StatusCode != 204 && resp.StatusCode != 200) {
		log.Panic("Failed to do HTTP request:", err)
		// panic(err)
	}
	defer resp.Body.Close()

	// Print the response status and body
	log.Info("Response Status:", resp.Status)
	log.Info("Response Body:", resp.Body)
	// fmt.Println("Response Status:", resp.Status)
	// fmt.Println("Response Body:")
	// io.Copy(os.Stdout, resp.Body)
}

func WriteToNexus(bodystring, filename, team, appname, envdc, version, region string, c context.Context) {
	WriteToNexusInter(bodystring, "fls-aflm", filename, func() string {
		return GetRepoPath(team, appname, envdc, version, region)
	}, c)
	// // Open the file to be uploaded
	// // file, err := os.Open("1.txt")
	// // if err != nil {
	// // 	panic(err)
	// // }
	// // defer file.Close()

	// log := logagent.InstArch(c)
	// // Create a new HTTP request
	// req, err := http.NewRequest("POST", *filesets.Nexusurl+"/service/rest/v1/components?repository=fls-aflm", nil)
	// if err != nil {
	// 	log.Panic("Failed to create HTTP request:", err)
	// }

	// // Set basic authentication header
	// req.SetBasicAuth(*filesets.Nexususr, *filesets.Nexuspass)

	// // Create a multipart form
	// body := &bytes.Buffer{}
	// writer := multipart.NewWriter(body)

	// // Add the directory field to the form
	// err = writer.WriteField("raw.directory", GetRepoPath(team, appname, envdc, version, region))
	// if err != nil {
	// 	log.Panic("Failed to WriteField raw.directory:", err)
	// 	// panic(err)
	// }

	// err = writer.WriteField("raw.asset1.filename", filename)
	// if err != nil {
	// 	log.Panic("Failed to WriteField raw.asset1.filename:", err)
	// 	// panic(err)
	// }

	// // Create a file part for the file field
	// filePart, err := writer.CreateFormFile("raw.asset1", filename)
	// if err != nil {
	// 	log.Panic("Failed to CreateFormFile raw.asset1:", err)
	// }
	// // filePart.Write(bodybytes)
	// // Copy the file content to the file part
	// stringreader := strings.NewReader(bodystring)
	// _, err = io.Copy(filePart, stringreader)
	// if err != nil {
	// 	log.Panic("Failed to copy io:", err)
	// }

	// // Close the multipart writer to finalize the form data
	// err = writer.Close()
	// if err != nil {
	// 	log.Panic("Failed to close writer:", err)
	// 	// panic(err)
	// }

	// // Set the request body as the form data
	// req.Body = io.NopCloser(body)
	// req.Header.Set("Content-Type", writer.FormDataContentType())

	// // Create an HTTP client and make the request
	// client := http.DefaultClient
	// resp, err := client.Do(req)
	// if err != nil || (resp.StatusCode != 204 && resp.StatusCode != 200) {
	// 	log.Panic("Failed to do HTTP request:", err)
	// 	// panic(err)
	// }
	// defer resp.Body.Close()

	// // Print the response status and body
	// log.Info("Response Status:", resp.Status)
	// log.Info("Response Body:", resp.Body)
	// // fmt.Println("Response Status:", resp.Status)
	// // fmt.Println("Response Body:")
	// // io.Copy(os.Stdout, resp.Body)
}

func WriteToAppPath(path, filename, appname string, configFileContent map[string]interface{}, env string, c context.Context) (string, error) {

	log := logagent.RecreateWith(c)
	// rediscli := redisops.Pool().Get()

	// defer rediscli.Close()

	// configFilePath := path
	// var filenamestr = "application-" + env + ".yml"

	log.Print(filename)

	writeContent := convertops.ConvertStrMapToYaml(&configFileContent, c)

	// err := Write(configFilePath, filenamestr, writeContent)
	// _, err := rediscli.Do("HSET", "confsolver-"+appname, filename, writeContent)
	// rediscli.Do("EXPIRE", "confsolver-"+appname, 60*10)
	kvmap := cacheops.GetKVMap()
	prefix := "confsolver-" + appname
	kvmap.SetkWithPrefixDuration(prefix, filename, writeContent, 10*60, c)
	// var err error
	// if ok, rediscli := redisops.Health(c); ok {

	// 	key := "confrepo-" + appname
	// 	_, err = rediscli.Pipelined(c, func(pipe redis.Pipeliner) error {
	// 		pipe.HSet(c, key, filename, writeContent)
	// 		pipe.Expire(c, key, 10*time.Minute)
	// 		return nil
	// 	})
	// 	if err != nil {
	// 		log.Error(err)
	// 		log.Error("redis set error")
	// 	}
	// } else {
	// 	err = fmt.Errorf("redis connection is not healthy")
	// }

	return writeContent, nil
}

// 获取指定目录下的所有文件,包含子目录下的文件
func GetAllFiles(dirPth string, c context.Context) []string {
	log := logagent.RecreateWith(c)
	var files []string
	dir, err := os.ReadDir(dirPth)
	if err != nil {
		log.Panic(err)
	}

	// PthSep := string(os.PathSeparator)
	//suffix = strings.ToUpper(suffix) //忽略后缀匹配的大小写

	for _, fi := range dir {
		if !fi.IsDir() { // 目录, 递归遍历
			// 过滤指定格式
			// ok := strings.HasSuffix(fi.Name(), ".go")
			files = append(files, fi.Name())
			// fileinfo := strings.Split(fi.Name(), ".")
			// if len(fileinfo) > 1 {

			// 	switch fileinfo[0] {
			// 	case "defaultconfig":
			// 	case "Dockerfile":
			// 	case "jenkins":
			// 	case "values":

			// 	}
			// }
		}
	}

	return files
}

// 將任意 go 值用 gob 編碼，並透過 snappy 壓縮寫入（streaming）
func WriteGobSnappy(v interface{}) ([]byte, error) {

	var buff bytes.Buffer
	sw := snappy.NewBufferedWriter(&buff)
	defer sw.Close()
	enc := gob.NewEncoder(sw)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	err := sw.Close()
	bytes := buff.Bytes()
	return bytes, err
}

// 從 gob+snappy 檔案讀出並解碼到 v（v 必須是指標）
func ReadGobSnappy(byties []byte, out interface{}) error {
	buff := bytes.NewBuffer(byties)
	sr := snappy.NewReader(buff)
	dec := gob.NewDecoder(sr)
	return dec.Decode(out)
}
