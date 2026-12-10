package library

import (
 "net/url"
 "strings"
 "regexp"
)

var slug = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]+$")
var categories = map[string]bool{"vehicles":true,"player":true,"maps":true,"scripts":true,"paintjobs":true,"weapons":true,"tools":true,"misc":true}
var filters = map[string]bool{"day":true,"week":true,"month":true,"all":true,"latest":true,"latest-uploads":true,"most-liked":true,"most-downloaded":true,"highest-rated":true,"featured":true,"trending":true,"sort":true,"tags":true}
func ModURL(raw string) (string,bool) {
 base,_:=url.Parse("https://www.gta5-mods.com/")
 u,e:=base.Parse(raw)
 if e!=nil || u.Scheme!="https" || (u.Host!="www.gta5-mods.com" && u.Host!="gta5-mods.com") || u.User!=nil {return "",false}
 p:=strings.Split(strings.Trim(u.Path,"/"),"/")
 if len(p)!=2 || !categories[p[0]] || !slug.MatchString(p[1]) || filters[strings.ToLower(p[1])] {return "",false}
 return "https://www.gta5-mods.com/"+p[0]+"/"+p[1],true
}
func UniqueMods(raw []string) []string {
 seen:=map[string]bool{}
 out:=[]string{}
 for _,v:=range raw {if u,ok:=ModURL(v);ok&&!seen[u]{seen[u]=true;out=append(out,u)}}
 return out
}
