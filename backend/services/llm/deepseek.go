package llm

// DeepSeek提供商
func NewDeepSeekProvider() Provider {
	return &BaseProvider{
		Name:            "DeepSeek",
		DefaultEndpoint: "https://api.deepseek.com/chat/completions",
	}
}
