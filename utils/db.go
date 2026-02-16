package utils

import (
	"errors"

	"gorm.io/gorm"
)

// DBHelper DB操作助手
type DBHelper struct {
	db *gorm.DB
}

// NewDBHelper 创建DB助手实例
func NewDBHelper(db *gorm.DB) *DBHelper {
	return &DBHelper{db: db}
}

// GetByID 根据ID查询单条记录（自动过滤软删除）
// model: 要查询的模型实例（指针）
// id: 记录ID
// return: 是否找到/错误
func (h *DBHelper) GetByID(model interface{}, id uint64) (bool, error) {
	err := h.db.Where("id = ? AND deleted = 0", id).First(model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetByCond 根据条件查询单条记录（自动过滤软删除）
// model: 要查询的模型实例（指针）
// cond: 查询条件（如："username = ? AND status = ?"）
// args: 条件参数
// return: 是否找到/错误
func (h *DBHelper) GetByCond(model interface{}, cond string, args ...interface{}) (bool, error) {
	// 拼接软删除条件
	cond = cond + " AND deleted = 0"
	err := h.db.Where(cond, args...).First(model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ListByCond 条件查询列表（自动过滤软删除）
// list: 结果列表（指针）
// cond: 查询条件
// args: 条件参数
// order: 排序（如："create_time DESC"）
// return: 错误
func (h *DBHelper) ListByCond(list interface{}, cond string, args []interface{}, order string) error {
	// 拼接软删除条件
	if cond != "" {
		cond = cond + " AND deleted = 0"
	} else {
		cond = "deleted = 0"
	}

	query := h.db.Where(cond, args...)
	if order != "" {
		query = query.Order(order)
	}
	return query.Find(list).Error
}

// PageByCond 条件分页查询（自动过滤软删除）
// list: 结果列表（指针）
// total: 总条数（指针）
// page: 页码
// pageSize: 页大小
// cond: 查询条件
// args: 条件参数
// order: 排序
// return: 错误
func (h *DBHelper) PageByCond(list interface{}, total *int64, page, pageSize int, cond string, args []interface{}, order string) error {
	// 拼接软删除条件
	if cond != "" {
		cond = cond + " AND deleted = 0"
	} else {
		cond = "deleted = 0"
	}

	// 查询总数
	if err := h.db.Model(list).Where(cond, args...).Count(total).Error; err != nil {
		return err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	query := h.db.Where(cond, args...).Offset(offset).Limit(pageSize)
	if order != "" {
		query = query.Order(order)
	}
	return query.Find(list).Error
}

// Create 创建记录
// model: 要创建的模型实例（指针）
// return: 错误
func (h *DBHelper) Create(model interface{}) error {
	return h.db.Create(model).Error
}

// UpdateByID 根据ID更新记录
// model: 要更新的模型实例（指针）
// id: 记录ID
// data: 要更新的字段（map）
// return: 错误
func (h *DBHelper) UpdateByID(model interface{}, id uint64, data map[string]interface{}) error {
	// 确保不更新软删除字段
	delete(data, "deleted")
	return h.db.Model(model).Where("id = ? AND deleted = 0", id).Updates(data).Error
}

// SoftDelete 软删除记录
// model: 模型实例（指针）
// id: 记录ID
// return: 错误
func (h *DBHelper) SoftDelete(model interface{}, id uint64) error {
	return h.db.Model(model).Where("id = ? AND deleted = 0", id).Update("deleted", 1).Error
}

// Delete 删除记录（硬删除）
// model: 模型实例（指针）
// id: 记录ID
// return: 错误
func (h *DBHelper) Delete(model interface{}, id uint64) error {
	return h.db.Delete(model, id).Error
}

// UpdateByCond 根据条件更新记录
// model: 要更新的模型实例（指针）
// data: 要更新的字段（map）
// cond: 查询条件
// args: 条件参数
// return: 错误
func (h *DBHelper) UpdateByCond(model interface{}, data map[string]interface{}, cond string, args ...interface{}) error {
	// 确保不更新软删除字段
	delete(data, "deleted")
	// 拼接软删除条件
	if cond != "" {
		cond = cond + " AND deleted = 0"
	} else {
		cond = "deleted = 0"
	}
	return h.db.Model(model).Where(cond, args...).Updates(data).Error
}

// GetAllByCond 获取所有符合条件的记录
// model: 结果列表（指针）
// cond: 查询条件
// args: 条件参数
// return: 错误
func (h *DBHelper) GetAllByCond(model interface{}, cond string, args ...interface{}) error {
	// 拼接软删除条件
	if cond != "" {
		cond = cond + " AND deleted = 0"
	} else {
		cond = "deleted = 0"
	}
	return h.db.Where(cond, args...).Find(model).Error
}

// Transaction 事务执行
// fn: 事务内执行的函数
// return: 错误
func (h *DBHelper) Transaction(fn func(tx *gorm.DB) error) error {
	return h.db.Transaction(fn)
}

// CheckUserOwnership 检查记录是否属于指定用户（通用权限校验）
// table: 表名
// id: 记录ID
// userID: 用户ID
// userColumn: 用户ID字段名（如：user_id/owner_id）
// return: 是否拥有/错误
func (h *DBHelper) CheckUserOwnership(table string, id, userID uint64, userColumn string) (bool, error) {
	var count int64
	err := h.db.Table(table).
		Where("id = ? AND "+userColumn+" = ? AND deleted = 0", id, userID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
