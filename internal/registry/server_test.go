package registry

import (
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
