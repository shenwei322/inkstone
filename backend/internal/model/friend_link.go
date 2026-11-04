package model

import "time"

// FriendLink is a blogroll entry with health-check metadata.
type FriendLink struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"size:100;not null" json:"name"`
	URL         string `gorm:"size:500;not null" json:"url"` // 友链跳转地址
	CheckURL    string `gorm:"size:500" json:"check_url"`    // 检测页面（为空则用 URL）
	IconURL     string `gorm:"size:500" json:"icon_url"`     // 网站图标
	Description string `gorm:"size:255" json:"description"`  // 简介（可选）
	// GroupName 是前台的分组名（如「技术博客」「生活随笔」）。空串归入默认分组。
	// 列名必须显式写成 group_name：group 是 SQL 保留字，gorm 直接按字段名
	// 映射会生成非法标识符，AutoMigrate 直接报错。
	GroupName string `gorm:"size:50;column:group_name" json:"group_name"`
	SortOrder int    `gorm:"not null;default:0" json:"sort_order"`
	Available bool   `gorm:"not null;default:true" json:"available"` // 最近一次检测是否可达
	// LastError 是最近一次检测失败的原因（"连接超时" / "HTTP 502" 等），
	// 可达时清空。前台据此告诉访客「为什么这个链接不能用」，
	// 而不是只显示一句笼统的「链接失效」。
	LastError     string     `gorm:"size:200" json:"last_error"`
	LastCheckedAt *time.Time `json:"last_checked_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
