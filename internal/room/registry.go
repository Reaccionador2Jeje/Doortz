package room

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type RegistryPackage struct {
	Name string `json:"name"`
	Version string `json:"version"`
	Description string `json:"description"`
	Download string `json:"download"`
	SHA256 string `json:"sha256"`
	PublishedAt time.Time `json:"published_at"`
}

func RegistryURL() string {
	if v:=strings.TrimRight(os.Getenv("ROOM_REGISTRY_URL"),"/");v!=""{return v}
	return "http://127.0.0.1:8080"
}
func tokenPath()(string,error){h,e:=os.UserHomeDir();if e!=nil{return "",e};return filepath.Join(h,".room","credentials"),nil}
func SaveRegistryToken(token string)error{if strings.TrimSpace(token)==""{return fmt.Errorf("token cannot be empty")};p,e:=tokenPath();if e!=nil{return e};if e=os.MkdirAll(filepath.Dir(p),0700);e!=nil{return e};return os.WriteFile(p,[]byte(strings.TrimSpace(token)),0600)}
func RegistryToken()(string,error){p,e:=tokenPath();if e!=nil{return "",e};b,e:=os.ReadFile(p);if e!=nil{return "",fmt.Errorf("not logged in; run room login <token>")};return strings.TrimSpace(string(b)),nil}
func registryRequest(method,path string,body io.Reader,auth bool)(*http.Response,error){req,e:=http.NewRequest(method,RegistryURL()+path,body);if e!=nil{return nil,e};req.Header.Set("User-Agent","Room-Package-Manager/0.2");if auth{t,e:=RegistryToken();if e!=nil{return nil,e};req.Header.Set("Authorization","Bearer "+t)};return (&http.Client{Timeout:45*time.Second}).Do(req)}
func RegistrySearch(query string)([]RegistryPackage,error){resp,e:=registryRequest("GET","/v1/packages?q="+urlQuery(query),nil,false);if e!=nil{return nil,e};defer resp.Body.Close();if resp.StatusCode!=200{return nil,fmt.Errorf("registry returned %s",resp.Status)};var out []RegistryPackage;e=json.NewDecoder(resp.Body).Decode(&out);return out,e}
func urlQuery(s string)string{r:=strings.NewReplacer("%","%25"," ","%20","+","%2B","#","%23","&","%26","?","%3F");return r.Replace(s)}
func PublishToRegistry(dir string) (RegistryPackage,error) {
	m,_,e:=Load(dir);if e!=nil{return RegistryPackage{},e};archive,_,e:=Build(dir);if e!=nil{return RegistryPackage{},e}
	var body bytes.Buffer;mw:=multipart.NewWriter(&body);_ = mw.WriteField("name",m.Name);_ = mw.WriteField("version",m.Version);_ = mw.WriteField("description",m.Description)
	part,e:=mw.CreateFormFile("file",filepath.Base(archive));if e!=nil{return RegistryPackage{},e};f,e:=os.Open(archive);if e!=nil{return RegistryPackage{},e};_,e=io.Copy(part,f);f.Close();if e!=nil{return RegistryPackage{},e};if e=mw.Close();e!=nil{return RegistryPackage{},e}
	resp,e:=registryRequest("POST","/v1/packages",&body,true);if e!=nil{return RegistryPackage{},e};defer resp.Body.Close();if resp.StatusCode!=201{b,_:=io.ReadAll(io.LimitReader(resp.Body,4096));return RegistryPackage{},fmt.Errorf("publish failed (%s): %s",resp.Status,strings.TrimSpace(string(b)))}
	var p RegistryPackage;e=json.NewDecoder(resp.Body).Decode(&p);return p,e
}
func InstallFromRegistry(name string,global bool)(RegistryPackage,error){
	resp,e:=registryRequest("GET","/v1/packages/"+urlQuery(name),nil,false);if e!=nil{return RegistryPackage{},e};if resp.StatusCode!=200{resp.Body.Close();return RegistryPackage{},fmt.Errorf("package %q not found (%s)",name,resp.Status)};var p RegistryPackage;e=json.NewDecoder(resp.Body).Decode(&p);resp.Body.Close();if e!=nil{return p,e}
	dl,e:=registryRequest("GET","/v1/packages/"+urlQuery(name)+"/"+urlQuery(p.Version)+"/download",nil,false);if e!=nil{return p,e};defer dl.Body.Close();if dl.StatusCode!=200{return p,fmt.Errorf("download failed: %s",dl.Status)}
	tmp,e:=os.CreateTemp("","room-*.room");if e!=nil{return p,e};defer os.Remove(tmp.Name());_,e=io.Copy(tmp,io.LimitReader(dl.Body,32<<20+1));ce:=tmp.Close();if e!=nil{return p,e};if ce!=nil{return p,ce};if e=verifyArchiveChecksum(tmp.Name(),p.SHA256);e!=nil{return p,e};if _,_,e=Install(tmp.Name(),global);e!=nil{return p,e};return p,nil
}

func verifyArchiveChecksum(path, expected string) error {
	if expected=="" { return fmt.Errorf("registry response did not include an archive checksum") }
	data,err:=os.ReadFile(path);if err!=nil{return err}
	sum:=sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]),expected){return fmt.Errorf("package checksum mismatch; archive was not installed")}
	return nil
}
