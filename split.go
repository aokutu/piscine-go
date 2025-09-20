// Empty file
package piscine 

func Split(s, sep string) []string {
var start int
var end int 
newspecimen :=[]string{}
for a:=0;a<=len(s)-1;a++{

	if string(s[a])==sep{
end =a
newspecimen=append(newspecimen,string(s[start:end]))
start =end+1
	}
}
newspecimen=append(newspecimen,string(s[start:]))

  return newspecimen
}