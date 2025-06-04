package enum

type HeadlessStrategy string

const (
	HeadlessStrategyFalse HeadlessStrategy = "false"
	HeadlessStrategyTrue  HeadlessStrategy = "true"
	HeadlessStrategySmart HeadlessStrategy = "smart"
)

type ContentParserType string

const (
	ContentParserHtml ContentParserType = "html"
)
