package custom_text

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/nopdan/rose/model"
	"github.com/nopdan/rose/util"
)

func TestCustomText_BaiduToQQ(t *testing.T) {
	testdataPath := "../../testdata/baidupinyin.txt"
	src := model.NewFileSource(testdataPath)

	importer := NewBaiduPinyin()
	importer.LogLevel = model.LogDebug
	entries, err := importer.Import(src)
	if err != nil {
		t.Fatalf("import failed: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no entries imported")
	}

	exporter := NewQQPinyin()
	var buf bytes.Buffer
	if err := exporter.Export(entries, &buf); err != nil {
		t.Fatalf("export failed: %v", err)
	}
	os.WriteFile("test_export.txt", buf.Bytes(), 0o644)

	decoded := util.NewEncoding("UTF-16LE").Decode(buf.Bytes())
	decoded = strings.TrimPrefix(decoded, "\uFEFF")

	expected := "a'bao'zhi'gong 阿保之功 1"
	if !strings.Contains(decoded, expected) {
		t.Fatalf("export content missing expected line: %s", expected)
	}
}

func TestCustomText_DuoduoToQQ(t *testing.T) {
	testdataPath := "../../testdata/duoduo.txt"
	src := model.NewFileSource(testdataPath)

	importer := NewDuoduoWubi()
	importer.LogLevel = model.LogDebug
	entries, err := importer.Import(src)
	if err != nil {
		t.Fatalf("import failed: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no entries imported")
	}

	exporter := NewBaiduShouji()
	var buf bytes.Buffer
	if err := exporter.Export(entries, &buf); err != nil {
		t.Fatalf("export failed: %v", err)
	}
	os.WriteFile("test_export.txt", buf.Bytes(), 0o644)
}

func TestRimePinyin(t *testing.T) {
	testdataPath := "../../testdata/rime_sample.dict.yaml"
	src := model.NewFileSource(testdataPath)
	f := NewRimePinyin()
	f.LogLevel = model.LogDebug
	entries, err := f.Import(src)
	if err != nil {
		t.Fatalf("import failed: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no entries imported")
	}
}

func TestCustomText_UserPhraseImportStopsAtLiteral(t *testing.T) {
	data := "你好,nh,1\r\n世界,ja,2"
	entries, err := NewUserPhrase().Import(model.NewBytesSource("x.txt", []byte(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	want := []struct {
		word, code string
		rank       int
	}{{"你好", "nh", 1}, {"世界", "ja", 2}}
	for i, w := range want {
		e := entries[i]
		if e.Word != w.word || e.Code == nil || e.Code.String() != w.code || e.Rank != w.rank {
			t.Errorf("entry %d = %q %v %d, want %q %q %d", i, e.Word, e.Code, e.Rank, w.word, w.code, w.rank)
		}
	}
}
