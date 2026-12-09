package main

import("archive/zip";"bytes";"encoding/binary";"fmt";"io";"os";"path/filepath";"strings")
func main(){
 b,e:=os.ReadFile(os.Args[1]);if e!=nil{panic(e)};root,e:=filepath.Abs(os.Args[2]);if e!=nil{panic(e)};os.MkdirAll(root,0755)
 inventory,_:=os.Create(filepath.Join(root,"archives.txt"));defer inventory.Close()
 count:=0
 for pos:=0;pos<len(b)-22;{
  n:=bytes.Index(b[pos:],[]byte{'P','K',5,6});if n<0{break};end:=pos+n;pos=end+4
  size:=int(binary.LittleEndian.Uint32(b[end+12:]));offset:=int(binary.LittleEndian.Uint32(b[end+16:]));comment:=int(binary.LittleEndian.Uint16(b[end+20:]));start:=end-size-offset;finish:=end+22+comment
  if start<0||finish>len(b){continue};z,e:=zip.NewReader(bytes.NewReader(b[start:finish]),int64(finish-start));if e!=nil||len(z.File)==0{continue};count++
  fmt.Fprintf(inventory,"archive %d offset=%d files=%d\n",count,start,len(z.File))
  for _,f:=range z.File{fmt.Fprintln(inventory,f.Name);name:=filepath.Clean(filepath.FromSlash(f.Name));if f.FileInfo().IsDir()||filepath.IsAbs(name)||name==".."||strings.HasPrefix(name,".."+string(os.PathSeparator))||strings.Contains(name,":"){continue}
   ext:=strings.ToLower(filepath.Ext(name));if filepath.Base(name)=="agoverlayd" {ext=".m"};switch ext{case ".dex",".go",".c",".h",".cpp",".java",".m",".mm",".inc",".mod",".sum",".md",".plist",".toml",".txt",".xml":default:continue}
   path:=filepath.Join(root,fmt.Sprintf("archive-%02d",count),name);os.MkdirAll(filepath.Dir(path),0755);r,e:=f.Open();if e!=nil{panic(e)};w,e:=os.Create(path);if e!=nil{panic(e)};_,e=io.Copy(w,io.LimitReader(r,32<<20));r.Close();w.Close();if e!=nil{panic(e)}
  }
 }
 fmt.Printf("Found %d embedded archives; source inventory: %s\n",count,root)
}
