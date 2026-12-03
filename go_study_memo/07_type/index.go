package main

type Alipay struct {
	AppId string
}

func (a Alipay) Pay(money float64) (string, float64) {
	return a.AppId, money
}

type WechatPay struct {
	WxId string
}

func (w WechatPay) Pay(money float64) (string, float64) {
	return w.WxId, money
}
