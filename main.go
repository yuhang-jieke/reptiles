package main

import "github.com/yuhang-jieke/reptiles/pkg"

func main() {
	pkg.Reptiles("https://air.1688.com/kapp/channel-fe/cps-4c-pc/sytm?type=1&offerIds=660390230106,574965204819,949033739317", ".offer-title.ellipsis")
	pkg.Image("https://air.1688.com/kapp/channel-fe/cps-4c-pc/sytm?type=1&offerIds=660390230106,574965204819,949033739317", `.offer-item__img`)
	pkg.Details("https://air.1688.com/kapp/channel-fe/cps-4c-pc/sytm?type=1&offerIds=660390230106,574965204819,949033739317", ".offer-title.ellipsis")
	pkg.GetSrd("https://air.1688.com/kapp/channel-fe/cps-4c-pc/sytm?type=1&offerIds=660390230106,574965204819,949033739317", ".offer-item__img")
}
