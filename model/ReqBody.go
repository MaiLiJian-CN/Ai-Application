
package model

type ReqBody struct {
	Uuid     string `json:"uuid" binding:"required"` // 假设uuid为必填项
	Conn     string `json:"conn"`
	RoleName string `json:"role_name"`
}
