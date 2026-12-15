package registry

import (
	"archive/zip"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSearchAndDownload(t *testing.T) {
	root:=t.TempDir(); dir:=filepath.Join(root,"hello","v1.0.0"); if err:=os.MkdirAll(dir,0755);err!=nil{t.Fatal(err)}
	p:=Package{Name:"hello",Version:"1.0.0",Description:"Example package"}
	b,_:=json.Marshal(p); if err:=os.WriteFile(filepath.Join(dir,"package.json"),b,0644);err!=nil{t.Fatal(err)}
	if err:=os.WriteFile(filepath.Join(dir,"hello-1.0.0.room"),[]byte("archive"),0644);err!=nil{t.Fatal(err)}
	s:=&Server{Root:root,Token:"secret"}
	rec:=httptest.NewRecorder(); s.Handler().ServeHTTP(rec,httptest.NewRequest("GET","/v1/packages?q=exam",nil))
	if rec.Code!=200 {t.Fatalf("search status %d",rec.Code)}
	var got []Package; if err:=json.Unmarshal(rec.Body.Bytes(),&got);err!=nil{t.Fatal(err)}
	if len(got)!=1||got[0].Name!="hello"{t.Fatalf("unexpected packages: %#v",got)}
	rec=httptest.NewRecorder(); s.Handler().ServeHTTP(rec,httptest.NewRequest("GET","/v1/packages/hello/1.0.0/download",nil))
	if rec.Code!=200||rec.Body.String()!="archive"{t.Fatalf("download failed: %d %q",rec.Code,rec.Body.String())}
}

func TestPublishRequiresToken(t *testing.T) {
	s:=&Server{Root:t.TempDir(),Token:"secret"}
	rec:=httptest.NewRecorder()
	s.Handler().ServeHTTP(rec,httptest.NewRequest("POST","/v1/packages",nil))
	if rec.Code!=401 { t.Fatalf("expected 401, got %d",rec.Code) }
}

func TestValidateArchiveMatchesManifest(t *testing.T) {
	path:=filepath.Join(t.TempDir(),"hello.room")
	f,err:=os.Create(path);if err!=nil{t.Fatal(err)}
	z:=zip.NewWriter(f)
	w,err:=z.Create("room.toml");if err!=nil{t.Fatal(err)}
	_,_=w.Write([]byte("[package]\nname = \"hello\"\nversion = \"1.0.0\"\n"))
	if err=z.Close();err!=nil{t.Fatal(err)};if err=f.Close();err!=nil{t.Fatal(err)}
	if err=validateArchive(path,"hello","1.0.0");err!=nil{t.Fatal(err)}
	if err=validateArchive(path,"other","1.0.0");err==nil{t.Fatal("expected package name mismatch")}
}

func TestVersionHistoryEndpoint(t *testing.T) {
	root:=t.TempDir()
	for _,version:=range []string{"1.0.0","2.0.0"} {
		dir:=filepath.Join(root,"sample","v"+version)
		if err:=os.MkdirAll(dir,0755);err!=nil{t.Fatal(err)}
		p:=Package{Name:"sample",Version:version}
		b,_:=json.Marshal(p)
		if err:=os.WriteFile(filepath.Join(dir,"package.json"),b,0644);err!=nil{t.Fatal(err)}
	}
	s:=&Server{Root:root}
	rec:=httptest.NewRecorder()
	s.Handler().ServeHTTP(rec,httptest.NewRequest("GET","/v1/packages/sample/versions",nil))
	if rec.Code!=200{t.Fatalf("expected 200, got %d",rec.Code)}
	var got []Package
	if err:=json.Unmarshal(rec.Body.Bytes(),&got);err!=nil{t.Fatal(err)}
	if len(got)!=2{t.Fatalf("expected two versions, got %d",len(got))}
}
