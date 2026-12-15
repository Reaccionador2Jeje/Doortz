package main

import (
	"flag"
	"fmt"
	"os"
	"github.com/Reaccionador2Jeje/Doortz/internal/room"
)

const version = "0.2.0"

func usage() {
	fmt.Printf("ROOM v%s — Doortz package manager\n", version)
	fmt.Println("Usage:")
	fmt.Println("  room init [dir] | build [dir] | resolve [dir] | info [dir]")
	fmt.Println("  room install <path-or-package> [-g] | uninstall <name> [-g] | list [-g]")
	fmt.Println("  room search <query> | login <token> | publish [dir]")
	fmt.Println("Environment: ROOM_REGISTRY_URL (default http://127.0.0.1:8080)")
}

func main() {
	if len(os.Args) < 2 { usage(); return }
	var err error
	switch os.Args[1] {
	case "-h", "--help", "help": usage()
	case "-v", "--version": fmt.Println("room v" + version)
	case "init":
		d := "."; if len(os.Args)>2 { d=os.Args[2] }; err=room.Init(d); if err==nil { fmt.Println("Initialized package",d) }
	case "build":
		d := "."; if len(os.Args)>2 { d=os.Args[2] }; var a,s string; a,s,err=room.Build(d); if err==nil { fmt.Println("Built:",a); fmt.Println("SHA-256:",s); fmt.Println("Note: Room packages source; native compilation is not implemented yet.") }
	case "resolve":
		d := "."; if len(os.Args)>2 { d=os.Args[2] }; var lock *room.Lockfile; lock,err=room.Resolve(d); if err==nil { fmt.Printf("Locked %d dependencies in %s/room.lock\n",len(lock.Packages),d) }
	case "install": err=install(os.Args[2:])
	case "uninstall": err=uninstall(os.Args[2:])
	case "list": err=list(os.Args[2:])
	case "info": d:="."; if len(os.Args)>2 { d=os.Args[2] }; err=info(d)
	case "login":
		if len(os.Args)!=3 { err=fmt.Errorf("usage: room login <token>") } else { err=room.SaveRegistryToken(os.Args[2]); if err==nil { fmt.Println("Registry token saved in ~/.room/credentials (0600).") } }
	case "search":
		if len(os.Args)<3 { err=fmt.Errorf("usage: room search <query>") } else { var p []room.RegistryPackage; p,err=room.RegistrySearch(join(os.Args[2:])); if err==nil { if len(p)==0 { fmt.Println("No packages found."); } else { for _,v:=range p { fmt.Printf("%s@%s  %s\n",v.Name,v.Version,v.Description) } } } }
	case "publish":
		d:="."; if len(os.Args)>2 { d=os.Args[2] }; var p room.RegistryPackage; p,err=room.PublishToRegistry(d); if err==nil { fmt.Printf("Published %s@%s\n",p.Name,p.Version) }
	default: usage(); err=fmt.Errorf("unknown command %q",os.Args[1])
	}
	if err!=nil { fmt.Fprintln(os.Stderr,"room:",err); os.Exit(1) }
}
func join(a []string) string { s:=""; for i,v:=range a { if i>0 {s+=" "}; s+=v }; return s }
func install(a []string) error {
	f:=flag.NewFlagSet("install",flag.ContinueOnError); g:=f.Bool("g",false,"global"); gl:=f.Bool("global",false,"global")
	if e:=f.Parse(a);e!=nil{return e}; if f.NArg()!=1{return fmt.Errorf("usage: room install <path-or-package> [-g]")}
	source:=f.Arg(0); global:=*g||*gl
	if _,e:=os.Stat(source);e==nil { n,v,e:=room.Install(source,global); if e==nil { scope:="locally";if global{scope="globally"};fmt.Printf("Installed %s@%s %s\n",n,v,scope) };return e }
	p,e:=room.InstallFromRegistry(source,global); if e==nil {scope:="locally";if global{scope="globally"};fmt.Printf("Installed %s@%s from Room Registry %s\n",p.Name,p.Version,scope)}; return e
}
func uninstall(a []string)error{f:=flag.NewFlagSet("uninstall",flag.ContinueOnError);g:=f.Bool("g",false,"global");gl:=f.Bool("global",false,"global");if e:=f.Parse(a);e!=nil{return e};if f.NArg()!=1{return fmt.Errorf("usage: room uninstall <name> [-g]")};return room.Uninstall(f.Arg(0),*g||*gl)}
func list(a []string)error{f:=flag.NewFlagSet("list",flag.ContinueOnError);g:=f.Bool("g",false,"global");gl:=f.Bool("global",false,"global");if e:=f.Parse(a);e!=nil{return e};n,e:=room.List(*g||*gl);if e!=nil{return e};if len(n)==0{fmt.Println("No packages installed.");return nil};for _,v:=range n{fmt.Println(v)};return nil}
func info(d string)error{m,r,e:=room.Load(d);if e!=nil{return e};fmt.Printf("%s@%s\n%s\nLanguage: %s\nEntry: %s\nRoot: %s\n",m.Name,m.Version,m.Description,m.Language,m.Entry,r);return nil}
