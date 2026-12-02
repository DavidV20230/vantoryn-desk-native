package news

import "testing"

func TestHeadlinePartsPreservesDashesAndSource(t *testing.T) {
	a, b := HeadlineParts("台股 - AI 科技日報 - 共同社")
	if a != "台股 - AI 科技日報" || b != "共同社" {
		t.Fatalf("split=%q,%q", a, b)
	}
	a, b = HeadlineParts("一篇沒有來源的新聞")
	if a != "一篇沒有來源的新聞" || b != "" {
		t.Fatal("split when no source")
	}
}
