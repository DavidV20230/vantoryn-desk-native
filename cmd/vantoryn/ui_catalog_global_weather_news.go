package main

var uiGlobalDataCatalog = map[string][3]string{
	"全球城市、郵遞區號或座標":                       {"全球城市、邮政编码或坐标", "City worldwide, postal code or coordinates", "世界の都市・郵便番号・緯度経度"},
	"座標無效：緯度需為 −90 至 90，經度需為 −180 至 180": {"坐标无效：纬度需为 −90 至 90，经度需为 −180 至 180", "Invalid coordinates. Latitude: −90 to 90; longitude: −180 to 180.", "座標が無効です。緯度は −90～90、経度は −180～180 です。"},
	"預報取得時間":             {"预报获取时间", "Forecast retrieved", "予報の取得時刻"},
	"地區頭條":               {"地区头条", "Top Stories", "トップニュース"},
	"美國":                 {"美国", "U.S.", "米国"},
	"日本":                 {"日本", "Japan", "日本"},
	"中國":                 {"中国", "China", "中国"},
	"%s版 · %d 則 · 更新 %s": {"%s版 · %d 条 · 更新 %s", "%s edition · %d stories · Updated %s", "%s版 · %d件 · 更新 %s"},
}
