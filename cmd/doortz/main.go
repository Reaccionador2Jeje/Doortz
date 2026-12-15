package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type action struct { kind, value string }
type behavior struct { name, initial string; handlers map[string][]action }
type instance struct { behavior *behavior; state string }
type parser struct { tokens []string; pos int }

var tokenRE = regexp.MustCompile(`"(?:\\.|[^"\\])*"|[A-Za-z_][A-Za-z0-9_.]*|[0-9]+|==|!=|<=|>=|[+*/%(){}-]|=`)

func lex(src string) []string {
	var out []string
	s := bufio.NewScanner(strings.NewReader(src))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "//") { continue }
		tokens := tokenRE.FindAllString(line, -1)
		out = append(out, tokens...)
		if len(tokens) > 0 && tokens[len(tokens)-1] != "{" {
			out = append(out, ";")
		}
	}
	return out
}
func (p *parser) peek() string { if p.pos >= len(p.tokens) { return "" }; return p.tokens[p.pos] }
func (p *parser) take() string { v:=p.peek(); if v!="" { p.pos++ }; return v }
func (p *parser) expect(w string) error { if v:=p.take(); v!=w { return fmt.Errorf("expected %q, got %q",w,v) }; return nil }
func (p *parser) ident() (string,error) { v:=p.take(); if v==""||v=="{"||v=="}"||v==";" { return "",fmt.Errorf("expected identifier") }; return v,nil }
func (p *parser) skipLines() { for p.peek()==";" { p.take() } }

type value struct { kind string; text string; number int64; boolean bool }
func (v value) String() string { switch v.kind { case "string": return v.text; case "number": return strconv.FormatInt(v.number,10); case "bool": return strconv.FormatBool(v.boolean) }; return "nil" }
type expression struct { tokens []string; pos int; vars map[string]value; instances map[string]*instance }
func (e *expression) peek() string { if e.pos>=len(e.tokens) { return "" }; return e.tokens[e.pos] }
func (e *expression) take() string { v:=e.peek(); if v!="" { e.pos++ }; return v }
func precedence(op string) int { switch op { case "==","!=": return 1; case "+","-": return 2; case "*","/","%": return 3 }; return 0 }
func (e *expression) parse(min int) (value,error) {
	t:=e.take()
	var left value
	switch {
	case t=="": return value{},fmt.Errorf("expected expression")
	case t=="(": v,err:=e.parse(1); if err!=nil{return value{},err}; if e.take()!=")"{return value{},fmt.Errorf("expected )")}; left=v
	case strings.HasPrefix(t,"\""): s,err:=strconv.Unquote(t); if err!=nil{return value{},err}; left=value{kind:"string",text:s}
	case t=="true"||t=="false": left=value{kind:"bool",boolean:t=="true"}
	case t=="-": v,err:=e.parse(4); if err!=nil{return value{},err}; if v.kind!="number"{return value{},fmt.Errorf("unary - requires a number")}; left=value{kind:"number",number:-v.number}
	default:
		if n,err:=strconv.ParseInt(t,10,64); err==nil { left=value{kind:"number",number:n}
		} else if strings.Contains(t,".") { parts:=strings.Split(t,"."); if len(parts)==2&&parts[1]=="state" { i:=e.instances[parts[0]]; if i==nil{return value{},fmt.Errorf("unknown instance %q",parts[0])}; left=value{kind:"string",text:i.state} } else { return value{},fmt.Errorf("unknown property %q",t) }
		} else if v,ok:=e.vars[t]; ok { left=v } else { return value{},fmt.Errorf("undefined variable %q",t) }
	}
	for precedence(e.peek())>=min && precedence(e.peek())>0 {
		op:=e.take(); prec:=precedence(op); right,err:=e.parse(prec+1); if err!=nil{return value{},err}
		switch op {
		case "+":
			if left.kind=="string"||right.kind=="string" { left=value{kind:"string",text:left.String()+right.String()} } else if left.kind=="number"&&right.kind=="number" { left=value{kind:"number",number:left.number+right.number} } else { return value{},fmt.Errorf("+ expects two numbers or a string") }
		case "-","*","/","%":
			if left.kind!="number"||right.kind!="number"{return value{},fmt.Errorf("%s expects numbers",op)}
			if (op=="/"||op=="%")&&right.number==0{return value{},fmt.Errorf("division by zero")}
			switch op {case "-":left.number-=right.number;case "*":left.number*=right.number;case "/":left.number/=right.number;case "%":left.number%=right.number}
		case "==","!=":
			eq:=left.kind==right.kind&&left.String()==right.String(); if op=="!="{eq=!eq}; left=value{kind:"bool",boolean:eq}
		}
	}
	return left,nil
}
func eval(tokens []string, vars map[string]value, instances map[string]*instance)(value,error){ e:=&expression{tokens:tokens,vars:vars,instances:instances}; v,err:=e.parse(1); if err==nil&&e.peek()!=""{err=fmt.Errorf("unexpected token %q",e.peek())}; return v,err }

func parse(src string)([]*behavior,[][]string,error){
	p:=&parser{tokens:lex(src)}; var defs []*behavior; var cmds [][]string
	for p.peek()!="" { p.skipLines(); if p.peek()=="" {break}; switch p.take() {
	case "behavior":
		name,e:=p.ident(); if e!=nil{return nil,nil,e}; if e=p.expect("{");e!=nil{return nil,nil,e}; b:=&behavior{name:name,handlers:map[string][]action{}}
		for p.peek()!="}"&&p.peek()!="" { p.skipLines(); if p.peek()=="}"{break}; switch p.take() {
		case "state": if b.initial!=""{return nil,nil,fmt.Errorf("%s: initial state already declared",name)}; b.initial,e=p.ident();if e!=nil{return nil,nil,e}
		case "on":
			ev,x:=p.ident();if x!=nil{return nil,nil,x};if x=p.expect("{");x!=nil{return nil,nil,x};var acts []action
			for p.peek()!="}"&&p.peek()!="" {p.skipLines();if p.peek()=="}"{break};kind:=p.take();if kind!="set"&&kind!="emit"{return nil,nil,fmt.Errorf("unknown action %q",kind)};if kind=="set"{if x=p.expect("state");x!=nil{return nil,nil,x}};v,x:=p.ident();if x!=nil{return nil,nil,x};acts=append(acts,action{kind,v})}
			if x=p.expect("}");x!=nil{return nil,nil,x};if _,ok:=b.handlers[ev];ok{return nil,nil,fmt.Errorf("duplicate handler %q",ev)};b.handlers[ev]=acts
		default:return nil,nil,fmt.Errorf("%s: expected state or on",name)
		}}
		if e=p.expect("}");e!=nil{return nil,nil,e};if b.initial==""{return nil,nil,fmt.Errorf("%s has no initial state",name)};defs=append(defs,b)
	case "create":
		b,e:=p.ident();if e!=nil{return nil,nil,e};if e=p.expect("as");e!=nil{return nil,nil,e};n,e:=p.ident();if e!=nil{return nil,nil,e};cmds=append(cmds,[]string{"create",b,n})
	case "send":
		n,e:=p.ident();if e!=nil{return nil,nil,e};ev,e:=p.ident();if e!=nil{return nil,nil,e};cmds=append(cmds,[]string{"send",n,ev})
	case "let":
		n,e:=p.ident();if e!=nil{return nil,nil,e};if e=p.expect("=");e!=nil{return nil,nil,e};var ex []string;for p.peek()!=""&&p.peek()!=";"{ex=append(ex,p.take())};cmds=append(cmds,append([]string{"let",n},ex...))
	case "print":
		var ex []string;for p.peek()!=""&&p.peek()!=";"{ex=append(ex,p.take())};if len(ex)==0{return nil,nil,fmt.Errorf("print requires an expression")};cmds=append(cmds,append([]string{"print"},ex...))
	default:return nil,nil,fmt.Errorf("unexpected token %q",p.tokens[p.pos-1])
	}}
	return defs,cmds,nil
}
func run(src string) error { return runWithOutput(src, os.Stdout) }

func runWithOutput(src string, out io.Writer) error {
	defs,cmds,e:=parse(src);if e!=nil{return e};bs:=map[string]*behavior{};for _,b:=range defs{if bs[b.name]!=nil{return fmt.Errorf("duplicate behavior %q",b.name)};bs[b.name]=b}
	instances:=map[string]*instance{};vars:=map[string]value{}
	for _,c:=range cmds{switch c[0]{
	case "create":b:=bs[c[1]];if b==nil{return fmt.Errorf("unknown behavior %q",c[1])};if instances[c[2]]!=nil{return fmt.Errorf("instance %q already exists",c[2])};instances[c[2]]=&instance{b,b.initial}
	case "send":i:=instances[c[1]];if i==nil{return fmt.Errorf("unknown instance %q",c[1])};acts,ok:=i.behavior.handlers[c[2]];if !ok{return fmt.Errorf("%s does not handle %q",i.behavior.name,c[2])};for _,a:=range acts{if a.kind=="set"{i.state=a.value}else{fmt.Fprintf(out, "event: %s\n",a.value)}}
	case "let":if _,ok:=vars[c[1]];ok{return fmt.Errorf("variable %q is already defined",c[1])};v,err:=eval(c[2:],vars,instances);if err!=nil{return fmt.Errorf("let %s: %w",c[1],err)};vars[c[1]]=v
	case "print":v,err:=eval(c[1:],vars,instances);if err!=nil{return fmt.Errorf("print: %w",err)};fmt.Fprintln(out, v.String())
	}}
	return nil
}
func main(){
	if len(os.Args)<2||os.Args[1]=="--help"||os.Args[1]=="-h"{fmt.Println("Doortz v0.2.0\nUsage: doortz run <file.dor> | doortz --version");return}
	if os.Args[1]=="--version"||os.Args[1]=="-v"{fmt.Println("doortz v0.2.0");return}
	if os.Args[1]!="run"||len(os.Args)!=3{fmt.Fprintln(os.Stderr,"usage: doortz run <file.dor>");os.Exit(2)}
	data,e:=os.ReadFile(os.Args[2]);if e==nil{e=run(string(data))};if e!=nil{fmt.Fprintln(os.Stderr,"Doortz:",e);os.Exit(1)}
}
