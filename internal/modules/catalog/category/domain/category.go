package categorydomain

import (
	"strings"
	"time"

	"github.com/dujiao-next/internal/shared/jsonmap"
)

// Category 分类表
type Category struct {
	ID       uint         `gorm:"primarykey" json:"id"`                      // 主键
	ParentID uint         `gorm:"not null;default:0;index" json:"parent_id"` // 父分类ID，0 表示一级分类
	Slug     string       `gorm:"uniqueIndex;not null" json:"slug"`          // 唯一标识
	NameJSON jsonmap.JSON `gorm:"type:json;not null" json:"name"`            // 多语言名称
	Icon     string       `gorm:"type:varchar(500)" json:"icon"`             // 分类图标（图片路径）
	// EffectiveIcon 是运行时计算出的展示图标。它不落库，子分类没有自己的图标时
	// 继承最近的上级图标；Icon 始终保留分类自己设置的原始值。
	EffectiveIcon string     `gorm:"-" json:"effective_icon,omitempty"`
	SortOrder     int        `gorm:"default:0;index" json:"sort_order"`            // 排序权重
	IsActive      bool       `gorm:"not null;default:true;index" json:"is_active"` // 是否启用，停用后前台不展示
	CreatedAt     time.Time  `gorm:"index" json:"created_at"`                      // 创建时间
	DeletedAt     *time.Time `gorm:"index" json:"-"`                               // 软删除时间
}

// TableName 指定表名
func (Category) TableName() string {
	return "categories"
}

// DisplayIcon 返回分类最终用于展示的图标。
func (category *Category) DisplayIcon() string {
	if category == nil {
		return ""
	}
	if strings.TrimSpace(category.EffectiveIcon) != "" {
		return category.EffectiveIcon
	}
	return category.Icon
}

// ResolveEffectiveIcons 根据分类树计算展示图标，不会修改 Icon 字段。
// 这样父分类修改图标后，所有未单独设置图标的子分类都会自动跟随变化。
func ResolveEffectiveIcons(categories []Category) {
	byID := make(map[uint]*Category, len(categories))
	for index := range categories {
		categories[index].EffectiveIcon = ""
		byID[categories[index].ID] = &categories[index]
	}

	visiting := make(map[uint]bool, len(categories))
	var resolve func(*Category) string
	resolve = func(category *Category) string {
		if category == nil {
			return ""
		}
		if strings.TrimSpace(category.Icon) != "" {
			return category.Icon
		}
		if strings.TrimSpace(category.EffectiveIcon) != "" {
			return category.EffectiveIcon
		}
		if category.ParentID == 0 || visiting[category.ID] {
			return ""
		}
		parent := byID[category.ParentID]
		if parent == nil {
			return ""
		}
		visiting[category.ID] = true
		icon := resolve(parent)
		delete(visiting, category.ID)
		category.EffectiveIcon = icon
		return icon
	}

	for index := range categories {
		resolve(&categories[index])
	}
}
