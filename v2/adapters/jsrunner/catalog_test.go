package jsrunner

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCatalogPinsSourceAndCopiesPublicMetadata(t *testing.T) {
	template := testTemplate(t, `export default async()=>({secret:'private-source'})`)
	before := template.Digest()
	m := template.Manifest()
	m.Tools[0].Capability = "changed"
	m.InputSchema[0] = 'x'
	if template.manifest.Tools[0].Capability != "test.echo" || template.manifest.InputSchema[0] != '{' || template.Digest() != before {
		t.Fatal("外部修改了已固定模板")
	}
	public, _ := json.Marshal(template.Manifest())
	if strings.Contains(string(public), "private-source") || strings.Contains(string(public), "main.mjs") {
		t.Fatal("公开信息泄漏源码")
	}
	changed := testTemplate(t, `export default async()=>({secret:'changed-source'})`)
	if changed.Digest() == before {
		t.Fatal("同版本源码变化没有改变摘要")
	}
	if err := template.Validate([]byte(`{"code":"injected"}`)); err == nil {
		t.Fatal("参数中允许额外代码字段")
	}
}

func TestCatalogRejectsDuplicateVersionsAndInvalidManifests(t *testing.T) {
	m := `{"id":"test","version":"1","name":"测试","description":"","timeoutSec":3,"maxCalls":3,"inputSchema":{"type":"object","additionalProperties":false,"properties":{}},"tools":[]}`
	files := fstest.MapFS{
		"templates/a/manifest.json": &fstest.MapFile{Data: []byte(m)}, "templates/a/main.mjs": &fstest.MapFile{Data: []byte(`export default async()=>null`)},
		"templates/b/manifest.json": &fstest.MapFile{Data: []byte(m)}, "templates/b/main.mjs": &fstest.MapFile{Data: []byte(`export default async()=>null`)},
	}
	if _, err := Load(files); err == nil {
		t.Fatal("接受重复版本")
	}
	delete(files, "templates/b/manifest.json")
	files["templates/a/manifest.json"].Data = []byte(m + `{}`)
	if _, err := Load(files); err == nil {
		t.Fatal("接受尾部附加 JSON")
	}
}
