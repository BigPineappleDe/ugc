package repository

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:39:28
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcCategories struct {
	CategoryId   int64  `db:"category_id" json:"category_id"`     //类别ID
	CategoryName string `db:"category_name" json:"category_name"` //类别名称，如：编程、数据库
	CategoryDesc string `db:"category_desc" json:"category_desc"` //类别描述
	IsDisplay    int    `db:"is_display" json:"is_display"`       //是否显示 0-否；1-是
	Sort         int    `db:"sort" json:"-"`                      //排序，越小越前
	Deleted      int    `db:"deleted" json:"-"`                   //删除状态：0-未删除；1-已删除
	DeletedAt    int64  `db:"deleted_at" json:"-"`                //删除时间
	UpdatedAt    int64  `db:"updated_at" json:"-"`                //更新时间
	CreatedAt    int64  `db:"created_at" json:"-"`                //创建时间
}

// UgcCategoriesRepository 数据交互接口
type UgcCategoriesRepository interface {
	GetList(isAdmin, isClient bool, categoryId int64, categoryName string) ([]UgcCategories, error)
	Add(params UgcCategories) (int64, error)
	Edit(params UgcCategories) error
	GetMap() (map[int64]*UgcCategories, error)
	Del(categoryId int64) error
}
