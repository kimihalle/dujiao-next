package domain

import "time"

// DeliveryLink 是账号类商品的交付入口。Token 只使用随机 UUID，不承载手机号、账号 ID 或 2FA。
type DeliveryLink struct {
	ID              uint       `gorm:"primarykey" json:"id"`
	FulfillmentID   uint       `gorm:"index;not null" json:"fulfillment_id"`
	Token           string     `gorm:"type:char(36);uniqueIndex;not null" json:"token"`
	ConnectionID    uint       `gorm:"index;not null" json:"-"`
	UpstreamOrderID uint       `gorm:"index;not null" json:"-"`
	AccountID       string     `gorm:"type:varchar(64);not null" json:"-"`
	Phone           string     `gorm:"type:varchar(64);not null" json:"-"`
	TwoFA           string     `gorm:"type:varchar(255)" json:"-"`
	Code            string     `gorm:"type:varchar(32)" json:"-"`
	AllowDownloads  bool       `gorm:"not null;default:false" json:"allow_downloads"`
	CreatedAt       time.Time  `gorm:"index" json:"created_at"`
	RevokedAt       *time.Time `gorm:"index" json:"revoked_at,omitempty"`
}

func (DeliveryLink) TableName() string { return "fulfillment_delivery_links" }
