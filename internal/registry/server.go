package registry

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Package struct {
	Name string `json:"name"`
	Version string `json:"version"`
	Description string `json:"description"`
	Download string `json:"download"`
	PublishedAt time.Time `json:"published_at"`
}

type Server struct { Root, Token string; MaxUpload int64 }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status":"ok","service":"room-registry"}) })
	mux.HandleFunc("GET /v1/packages", s.search)
	mux.HandleFunc("GET /v1/packages/{name}", s.info)
	mux.HandleFunc("GET /v1/packages/{name}/{version}/download", s.download)
	mux.HandleFunc("POST /v1/packages", s.publish)
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler { return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) { w.Header().Set("X-Content-Type-Options","nosniff"); w.Header().Set("Cache-Control","no-store"); next.ServeHTTP(w,r) }) }
func writeJSON(w http.ResponseWriter,status int,v any) { w.Header().Set("Content-Type","application/json"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(v) }
func (s *Server) packageDir(name string) string { return filepath.Join(s.Root,name) }
func (s *Server) search(w http.ResponseWriter,r *http.Request) {
	entries,err:=os.ReadDir(s.Root); if os.IsNotExist(err) { writeJSON(w,200,[]Package{}); return }; if err!=nil { writeJSON(w,500,map[string]string{"error":"registry storage unavailable"}); return }
	q:=strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q"))); out:=make([]Package,0)
	for _,e:=range entries { if !e.IsDir() { continue }; p,err:=s.readLatest(e.Name()); if err==nil && (q=="" || strings.Contains(strings.ToLower(p.Name+" "+p.Description),q)) { out=append(out,p) } }
	sort.Slice(out,func(i,j int)bool{return out[i].Name<out[j].Name}); writeJSON(w,200,out)
}
func (s *Server) info(w http.ResponseWriter,r *http.Request) {
	name:=r.PathValue("name"); if !validPart(name) { writeJSON(w,400,map[string]string{"error":"invalid package name"}); return }
	p,err:=s.readLatest(name); if err!=nil { writeJSON(w,404,map[string]string{"error":"package not found"}); return }; writeJSON(w,200,p)
}
func (s *Server) readLatest(name string)(Package,error) {
	entries,err:=os.ReadDir(s.packageDir(name)); if err!=nil{return Package{},err}
	var best Package
	for _,e:=range entries { if !e.IsDir()||!strings.HasPrefix(e.Name(),"v"){continue}; b,err:=os.ReadFile(filepath.Join(s.packageDir(name),e.Name(),"package.json")); if err!=nil{continue}; var p Package; if json.Unmarshal(b,&p)==nil && (best.Version==""||p.PublishedAt.After(best.PublishedAt)){best=p} }
	if best.Version=="" { return Package{},fmt.Errorf("not found") }; return best,nil
}
func (s *Server) download(w http.ResponseWriter,r *http.Request) {
	name,version:=r.PathValue("name"),r.PathValue("version"); if !validPart(name)||!validPart(version){http.Error(w,"invalid package",400);return}
	p:=filepath.Join(s.packageDir(name),"v"+version,name+"-"+version+".room")
	f,err:=os.Open(p); if err!=nil{http.Error(w,"package not found",404);return}; defer f.Close()
	w.Header().Set("Content-Type","application/octet-stream"); w.Header().Set("Content-Disposition",fmt.Sprintf("attachment; filename=%q",filepath.Base(p))); _,_=io.Copy(w,f)
}
func (s *Server) publish(w http.ResponseWriter,r *http.Request) {
	if s.Token=="" || r.Header.Get("Authorization")!="Bearer "+s.Token { writeJSON(w,401,map[string]string{"error":"valid registry token required"}); return }
	limit:=s.MaxUpload; if limit<=0 {limit=32<<20}; r.Body=http.MaxBytesReader(w,r.Body,limit)
	if err:=r.ParseMultipartForm(limit);err!=nil{writeJSON(w,400,map[string]string{"error":"invalid or oversized upload"});return}
	name,version:=r.FormValue("name"),r.FormValue("version"); if !validPart(name)||!validPart(version){writeJSON(w,400,map[string]string{"error":"invalid package name or version"});return}
	src,header,err:=r.FormFile("file"); if err!=nil{writeJSON(w,400,map[string]string{"error":"package archive is required"});return}; defer src.Close()
	if !strings.HasSuffix(strings.ToLower(header.Filename),".room"){writeJSON(w,400,map[string]string{"error":"upload must be a .room archive"});return}
	dir:=filepath.Join(s.packageDir(name),"v"+version); if err=os.MkdirAll(dir,0755);err!=nil{writeJSON(w,500,map[string]string{"error":"cannot store package"});return}
	tmp,err:=os.CreateTemp(dir,"upload-*.tmp"); if err!=nil{writeJSON(w,500,map[string]string{"error":"cannot store package"});return}; defer os.Remove(tmp.Name())
	n,err:=io.Copy(tmp,io.LimitReader(src,limit+1)); closeErr:=tmp.Close(); if err!=nil||closeErr!=nil||n>limit{writeJSON(w,400,map[string]string{"error":"invalid upload"});return}
	target:=filepath.Join(dir,name+"-"+version+".room"); if err=os.Rename(tmp.Name(),target);err!=nil{writeJSON(w,500,map[string]string{"error":"cannot finalize package"});return}
	p:=Package{Name:name,Version:version,Description:r.FormValue("description"),Download:"/v1/packages/"+name+"/"+version+"/download",PublishedAt:time.Now().UTC()}
	b,_:=json.MarshalIndent(p,"","  "); if err=os.WriteFile(filepath.Join(dir,"package.json"),b,0644);err!=nil{writeJSON(w,500,map[string]string{"error":"cannot write package metadata"});return}
	writeJSON(w,201,p)
}
func validPart(v string)bool { if v==""||v=="."||v==".."||len(v)>100{return false}; for _,c:=range v {if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='-'||c=='_'||c=='.'){return false}}; return true }
