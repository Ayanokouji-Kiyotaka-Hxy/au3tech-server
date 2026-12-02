package model

// ReferenceSample 引用位置样例：指出被谁引用
type ReferenceSample struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Note string `json:"note,omitempty"`
}

// DeleteReferenceInfo 删除前引用预检结果
type DeleteReferenceInfo struct {
	// Total 被引用的关联总数
	Total int `json:"total"`
	// Samples 引用位置样例（最多返回 10 条）
	Samples []ReferenceSample `json:"samples"`
	// Owners 归属对象（如工艺方案的所属材料）
	Owners []ReferenceSample `json:"owners,omitempty"`
	// Warnings 删除该对象会造成的额外影响提示
	Warnings []string `json:"warnings,omitempty"`
}
