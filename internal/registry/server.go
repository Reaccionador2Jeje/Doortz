package registry

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Package struct {
	Name string `json:"name"`
	Version string `json:"version"`
	Description string `json:"description"`
	Download string `json:"download"`
	SHA256 string `json:"sha256"`
	PublishedAt time.Time `json:"published_at"`
}

type Server struct { Root, Token string; MaxUpload int64 }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status":"ok","service":"room-registry"}) })
	mux.HandleFunc("GET /v1/packages", s.search)
	mux.HandleFunc("GET /v1/packages/{name}", s.info)
	mux.HandleFunc("GET /v1/packages/{name}/versions", s.versions)
	mux.HandleFunc("GET /v1/packages/{name}/{version}/download", s.download)
	mux.HandleFunc("POST /v1/packages", s.publish)
	return cors(securityHeaders(mux))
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
	target:=filepath.Join(dir,name+"-"+version+".room")
	if _,statErr:=os.Stat(target);statErr==nil { writeJSON(w,409,map[string]string{"error":"this package version already exists"});return }
	if err=validateArchive(tmp.Name(),name,version);err!=nil { writeJSON(w,400,map[string]string{"error":err.Error()});return }
	if err=os.Rename(tmp.Name(),target);err!=nil{writeJSON(w,500,map[string]string{"error":"cannot finalize package"});return}
	archiveBytes,readErr:=os.ReadFile(target); if readErr!=nil { writeJSON(w,500,map[string]string{"error":"cannot verify stored package"});return }
	sum:=sha256.Sum256(archiveBytes)
	p:=Package{Name:name,Version:version,Description:r.FormValue("description"),Download:"/v1/packages/"+name+"/"+version+"/download",SHA256:hex.EncodeToString(sum[:]),PublishedAt:time.Now().UTC()}
	b,_:=json.MarshalIndent(p,"","  "); if err=os.WriteFile(filepath.Join(dir,"package.json"),b,0644);err!=nil{writeJSON(w,500,map[string]string{"error":"cannot write package metadata"});return}
	writeJSON(w,201,p)
}
func validPart(v string)bool { if v==""||v=="."||v==".."||len(v)>100{return false}; for _,c:=range v {if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='-'||c=='_'||c=='.'){return false}}; return true }

func validateArchive(path,name,version string) error {
	z,err:=zip.OpenReader(path); if err!=nil{return fmt.Errorf("invalid .room ZIP archive")}
	defer z.Close()
	var manifest *zip.File
	var total uint64
	for _,f:=range z.File {
		clean:=filepath.Clean(filepath.FromSlash(f.Name))
		if filepath.IsAbs(clean)||clean==".."||strings.HasPrefix(clean,".."+string(filepath.Separator)){return fmt.Errorf("archive contains an unsafe path")}
		total+=f.UncompressedSize64
		if total>64<<20{return fmt.Errorf("archive expands beyond the 64 MiB safety limit")}
		if clean=="room.toml"{manifest=f}
	}
	if manifest==nil||manifest.UncompressedSize64>1<<20{return fmt.Errorf("archive must contain a room.toml manifest under 1 MiB")}
	rc,err:=manifest.Open();if err!=nil{return err};defer rc.Close()
	s:=bufio.NewScanner(rc); section:=""; foundName,foundVersion:="",""
	for s.Scan(){line:=strings.TrimSpace(s.Text());if strings.HasPrefix(line,"[")&&strings.HasSuffix(line,"]"){section=strings.TrimSpace(line[1:len(line)-1]);continue};if section!="package"{continue};parts:=strings.SplitN(line,"=",2);if len(parts)!=2{continue};key:=strings.TrimSpace(parts[0]);if key!="name"&&key!="version"{continue};value,err:=strconv.Unquote(strings.TrimSpace(parts[1]));if err!=nil{return fmt.Errorf("invalid room.toml package metadata")};if key=="name"{foundName=value}else{foundVersion=value}}
	if err=s.Err();err!=nil{return err};if foundName!=name||foundVersion!=version{return fmt.Errorf("archive manifest must declare %s@%s",name,version)}
	return nil
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin","*")
		w.Header().Set("Access-Control-Allow-Methods","GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers","Content-Type")
		if r.Method=="OPTIONS" { w.WriteHeader(http.StatusNoContent); return }
		next.ServeHTTP(w,r)
	})
}

func (s *Server) versions(w http.ResponseWriter,r *http.Request) {
	name:=r.PathValue("name")
	if !validPart(name) { writeJSON(w,400,map[string]string{"error":"invalid package name"});return }
	entries,err:=os.ReadDir(s.packageDir(name))
	if err!=nil { writeJSON(w,404,map[string]string{"error":"package not found"});return }
	out:=make([]Package,0,len(entries))
	for _,entry:=range entries {
		if !entry.IsDir()||!strings.HasPrefix(entry.Name(),"v"){continue}
		b,err:=os.ReadFile(filepath.Join(s.packageDir(name),entry.Name(),"package.json"));if err!=nil{continue}
		var p Package;if json.Unmarshal(b,&p)==nil{out=append(out,p)}
	}
	sort.Slice(out,func(i,j int)bool{return out[i].PublishedAt.After(out[j].PublishedAt)})
	writeJSON(w,200,out)
}
