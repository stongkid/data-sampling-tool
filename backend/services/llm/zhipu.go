package llm

// ZhipuProvider 智谱AI提供商
type ZhipuProvider struct {
	BaseProvider
}

// NewZhipuProvider 创建智谱AI提供商
func NewZhipuProvider() Provider {
	return &ZhipuProvider{
		BaseProvider: BaseProvider{
			Name:            "智谱AI",
			DefaultEndpoint: "https://open.bigmodel.cn/api/paas/v4/chat/completions",
		},
	}
}
