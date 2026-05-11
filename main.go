
package main
import ("encoding/json";"fmt";"net/http";"os")
func main() {
	ip := "myip"
	if len(os.Args) > 1 { ip = os.Args[1] }
	resp, err := http.Get("http://ip-api.com/json/"+ip+"?fields=status,message,country,regionName,city,zip,lat,lon,isp,org,as,query")
	if err != nil { fmt.Fprintln(os.Stderr,"Error:",err); os.Exit(1) }
	defer resp.Body.Close()
	var v any
	json.NewDecoder(resp.Body).Decode(&v)
	b,_:=json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

