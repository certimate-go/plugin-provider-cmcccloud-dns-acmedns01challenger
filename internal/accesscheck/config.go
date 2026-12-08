package accesscheck

const accessProviderType = "cmcccloud"

type accessConfig struct {
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
}
