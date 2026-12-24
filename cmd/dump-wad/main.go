package main
import (
  "fmt"
  "os"
  "path/filepath"
  "github.com/wii-tools/wadlib"
)
func main(){
  w,err:=wadlib.LoadWADFromFile(os.Args[1]); if err!=nil{panic(err)}
  out:=os.Args[2]
  os.MkdirAll(out,0755)
  for i:=0;i<int(w.TMD.NumberOfContents);i++{
    d,err:=w.GetContent(i); if err!=nil{fmt.Println(i,"ERR",err);continue}
    fn:=filepath.Join(out,fmt.Sprintf("content_%02d.bin",i))
    os.WriteFile(fn,d,0644)
    var head []byte
    if len(d)>8{head=d[:8]}else{head=d}
    fmt.Printf("content[%d] %dB head=%x -> %s\n",i,len(d),head,fn)
  }
}
