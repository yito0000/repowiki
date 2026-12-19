package summarize

// 呼び出しの種類。キャッシュキーの先頭と、プロンプトの golden（testdata/prompts/<種類>.golden）の名前に使う。
const (
	KindFile           = "file"
	KindPackage        = "package"
	KindModule         = "module"
	KindAPI            = "api"
	KindBuildDeploy    = "build-deploy"
	KindComponents     = "components"
	KindDatabase       = "database"
	KindDomain         = "domain"
	KindFeature        = "feature"
	KindInfrastructure = "infrastructure"
	KindOverview       = "overview"
	KindTestDesign     = "testdesign"
	KindUsageFlow      = "usageflow"
	KindUseCase        = "usecase"
	KindRules          = "rules"
)

// templateVersions は呼び出しの種類ごとのプロンプトのテンプレートの版。キャッシュキーに入る。
// 値はその種類のプロンプトの golden（改行を LF にそろえたもの）の SHA-256 の先頭 12 桁で、TestTemplateVersions が照合する。
// プロンプトを変えて golden を go test -update で書き直したら、テストが示す新しい値にここを書き換える。
// 書き換えた種類の要約だけが作り直され、repowiki の版を上げただけでは作り直されない。
var templateVersions = map[string]string{
	KindFile:           "9aa4660e8063",
	KindPackage:        "123c80ab5cb5",
	KindModule:         "fcfc7c5900d6",
	KindAPI:            "339d9af796d0",
	KindBuildDeploy:    "256430ac19e7",
	KindComponents:     "06ea30240ca3",
	KindDatabase:       "7a8b0538d0f3",
	KindDomain:         "83412ff5ea14",
	KindFeature:        "7dc7a6983bc3",
	KindInfrastructure: "a7071b9f365c",
	KindOverview:       "43cb2e18ac60",
	KindTestDesign:     "355d4facd0ef",
	KindUsageFlow:      "850b8f85a0bc",
	KindUseCase:        "21ab0b3131e4",
	KindRules:          "2f09430498f0",
}

// templateVersion は種類 kind のテンプレートの版を返す。表にない種類は呼び出し側の誤りなので panic する。
func templateVersion(kind string) string {
	v, ok := templateVersions[kind]
	if !ok {
		panic("summarize: no template version for " + kind)
	}
	return v
}
