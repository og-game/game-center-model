package models

import (
	"github.com/og-game/glib/stores/gormx"
	"gorm.io/datatypes"
)

const TableNameGameDiversionConfig = "game_diversion_config"

// GameDiversionConfig 游戏分流配置表
type GameDiversionConfig struct {
	ConfigId   int64                                      `json:"config_id" gorm:"config_id"`
	PlatformId int32                                      `json:"platform_id" gorm:"platform_id"` // 原游戏厂商id
	GameId     int32                                      `json:"game_id" gorm:"game_id"`         // 原游戏ID，根据厂商分流时（target_type=4）为0
	TargetType int8                                       `json:"target_type" gorm:"target_type"` // 类型 1 根据商户 2 根据币种 3 根据游戏 4 根据厂商
	TargetId   string                                     `json:"target_id" gorm:"target_id"`     // 目标id 1 商户ID 2 币种code 3 游戏ID 4 厂商ID
	Strategy   datatypes.JSONSlice[GameDiversionStrategy] `json:"strategy" gorm:"strategy"`       // 策略
	Status     int8                                       `json:"status" gorm:"status"`           // 状态 1 启用 2禁用
	gormx.Model
}

type GameDiversionStrategy struct {
	GameID       int64 `json:"game_id,omitempty" gorm:"game_id"`               // 目标游戏ID
	Weight       int64 `json:"weight" gorm:"weight"`                           // 权重
	MerchantID   int64 `json:"merchant_id,omitempty" gorm:"merchant_id"`       // 商户ID （根据游戏分流）
	SourceGameID int64 `json:"source_game_id,omitempty" gorm:"source_game_id"` // 来源游戏ID（根据厂商分流）
	TargetGameID int64 `json:"target_game_id,omitempty" gorm:"target_game_id"` // 目标游戏ID（根据厂商分流）
}

// TableName 表名称
func (*GameDiversionConfig) TableName() string {
	return TableNameGameDiversionConfig
}
