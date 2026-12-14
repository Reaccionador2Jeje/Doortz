package main
import("bufio";"fmt";"os";"regexp";"strings")
type action struct{kind,value string}
type behavior struct{name,initial string;handlers map[string][]action}
type instance struct{behavior *behavior;state string}
type parser struct{tokens []string;pos int}
var tokenRE=regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_.]*|[{}]`)
func lex(src string)[]string{var out []string;s:=bufio.NewScanner(strings.NewReader(src));for s.Scan(){line:=strings.TrimSpace(s.Text());if line==""||strings.HasPrefix(line,"//"){continue};out=append(out,tokenRE.FindAllString(line,-1)...)};return out}
func(p *parser)peek()string{if p.pos>=len(p.tokens){return ""};return p.tokens[p.pos]}
func(p *parser)take()string{v:=p.peek();if v!=""{p.pos++};return v}
func(p *parser)expect(w string)error{if v:=p.take();v!=w{return fmt.Errorf("expected %q, got %q",w,v)};return nil}
func(p *parser)ident()(string,error){v:=p.take();if v==""||v=="{"||v=="}"{return "",fmt.Errorf("expected identifier")};return v,nil}
func parse(src string)([]*behavior,[][]string,error){p:=&parser{tokens:lex(src)};var defs []*behavior;var cmds [][]string
for p.peek()!=""{switch p.take(){
case "behavior":name,e:=p.ident();if e!=nil{return nil,nil,e};if e=p.expect("{");e!=nil{return nil,nil,e};b:=&behavior{name:name,handlers:map[string][]action{}}
for p.peek()!="}"&&p.peek()!=""{switch p.take(){case "state":if b.initial!=""{return nil,nil,fmt.Errorf("%s: initial state already declared",name)};b.initial,e=p.ident();if e!=nil{return nil,nil,e}
case "on":ev,x:=p.ident();if x!=nil{return nil,nil,x};if x=p.expect("{");x!=nil{return nil,nil,x};var acts []action
for p.peek()!="}"&&p.peek()!=""{kind:=p.take();if kind!="set"&&kind!="emit"{return nil,nil,fmt.Errorf("unknown action %q",kind)};if kind=="set"{if x=p.expect("state");x!=nil{return nil,nil,x}};v,x:=p.ident();if x!=nil{return nil,nil,x};acts=append(acts,action{kind,v})}
if x=p.expect("}");x!=nil{return nil,nil,x};if _,ok:=b.handlers[ev];ok{return nil,nil,fmt.Errorf("duplicate handler %q",ev)};b.handlers[ev]=acts
default:return nil,nil,fmt.Errorf("%s: expected state or on",name)}}
if e=p.expect("}");e!=nil{return nil,nil,e};if b.initial==""{return nil,nil,fmt.Errorf("%s has no initial state",name)};defs=append(defs,b)
case "create":b,e:=p.ident();if e!=nil{return nil,nil,e};if e=p.expect("as");e!=nil{return nil,nil,e};n,e:=p.ident();if e!=nil{return nil,nil,e};cmds=append(cmds,[]string{"create",b,n})
case "send":n,e:=p.ident();if e!=nil{return nil,nil,e};ev,e:=p.ident();if e!=nil{return nil,nil,e};cmds=append(cmds,[]string{"send",n,ev})
case "print":v,e:=p.ident();if e!=nil{return nil,nil,e};cmds=append(cmds,[]string{"print",v})
default:return nil,nil,fmt.Errorf("unexpected token %q",p.tokens[p.pos-1])}}
return defs,cmds,nil}
func run(src string)error{defs,cmds,e:=parse(src);if e!=nil{return e};bs:=map[string]*behavior{};for _,b:=range defs{if bs[b.name]!=nil{return fmt.Errorf("duplicate behavior %q",b.name)};bs[b.name]=b};instances:=map[string]*instance{}
for _,c:=range cmds{switch c[0]{case "create":b:=bs[c[1]];if b==nil{return fmt.Errorf("unknown behavior %q",c[1])};if instances[c[2]]!=nil{return fmt.Errorf("instance %q already exists",c[2])};instances[c[2]]=&instance{b,b.initial}
case "send":i:=instances[c[1]];if i==nil{return fmt.Errorf("unknown instance %q",c[1])};acts,ok:=i.behavior.handlers[c[2]];if !ok{return fmt.Errorf("%s does not handle %q",i.behavior.name,c[2])};for _,a:=range acts{if a.kind=="set"{i.state=a.value}else{fmt.Printf("event: %s\n",a.value)}}
case "print":parts:=strings.Split(c[1],".");if len(parts)!=2||parts[1]!="state"{return fmt.Errorf("unsupported property %q",c[1])};i:=instances[parts[0]];if i==nil{return fmt.Errorf("unknown instance %q",parts[0])};fmt.Println(i.state)}};return nil}
func main(){if len(os.Args)<2||os.Args[1]=="--help"||os.Args[1]=="-h"{fmt.Println("Doortz v0.1.0\nUsage: doortz run <file.dor> | doortz --version");return};if os.Args[1]=="--version"||os.Args[1]=="-v"{fmt.Println("doortz v0.1.0");return};if os.Args[1]!="run"||len(os.Args)!=3{fmt.Fprintln(os.Stderr,"usage: doortz run <file.dor>");os.Exit(2)};data,e:=os.ReadFile(os.Args[2]);if e==nil{e=run(string(data))};if e!=nil{fmt.Fprintln(os.Stderr,"Doortz:",e);os.Exit(1)}}
