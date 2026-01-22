package pkg

import (
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func Details(address string, selector string) {
	url := launcher.New().
		Headless(false). // 调试阶段设为false，确认成功后再改为true
		Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36").
		Set("disable-blink-features", "AutomationControlled"). // 隐藏自动化特征
		MustLaunch()

	browser := rod.New().ControlURL(url).MustConnect()
	defer browser.MustClose()

	// 2. 访问列表页（移除URL中的空格）
	listPage := browser.MustPage(address)
	listPage.MustWaitLoad()

	// 3. 等待商品列表加载完成
	// 先等待列表容器出现
	listPage.Timeout(10 * time.Second).MustElement(selector)

	// 再等待具体的商品项出现
	err := listPage.Timeout(10 * time.Second).MustElement(selector).WaitVisible()
	if err != nil {
		fmt.Println("等待商品项超时:", err)
		// 截图调试
		listPage.MustScreenshot("list_debug.png")
		return
	}

	// 4. 简短暂停，确保所有商品加载完成
	time.Sleep(2 * time.Second)

	// 5. 获取所有商品项（超链接）
	offerItems := listPage.MustElements(selector)
	fmt.Printf("找到 %d 个商品项\n", len(offerItems))

	if len(offerItems) == 0 {
		fmt.Println("未找到任何商品项，请检查选择器")
		return
	}

	// 4. 点击第一个商品进入详情页
	fmt.Println("正在点击第一个商品...")
	firstItem := offerItems[0]
	firstItem.MustScrollIntoView()
	time.Sleep(500 * time.Millisecond)

	// 关键：监听页面跳转
	wait := listPage.MustWaitNavigation()
	firstItem.MustClick()
	wait() // 等待页面跳转完成

	// 5. 处理页面跳转/新标签页
	pages := browser.MustPages()
	var detailPage *rod.Page
	if len(pages) > 1 {
		detailPage = pages[len(pages)-1]
	} else {
		detailPage = listPage
	}

	// 6. 确认详情页已加载
	detailPage.MustWaitLoad()
	detailPage.MustWaitIdle()

	// 等待详情页关键元素出现（例如商品标题或图片）
	detailPage.Timeout(10 * time.Second).MustElement(selector)

	fmt.Printf("已进入详情页，URL: %s\n", detailPage.MustInfo().URL)

	// 9. 在详情页执行操作（示例：获取标题和截图）
	title, err := detailPage.Element(selector)
	if err == nil {
		titleText, _ := title.Text()
		fmt.Printf("商品标题: %s\n", titleText)
	}

	// 截图保存详情页
	detailPage.MustScreenshot("detail_page.png")
	fmt.Println("详情页已截图保存为 detail_page.png")

	// 可选：获取详情页的特定信息
	// 例如获取所有图片
	images := detailPage.MustElements(selector)
	fmt.Printf("详情页共有 %d 张图片\n", len(images))
	for i, img := range images {
		if src, err := img.Attribute("src"); err == nil && src != nil {
			fmt.Printf("图片 %d: %s\n", i+1, *src)
		}
	}
}

func GetSrd(address string, selector string) {
	// 启动浏览器（调试时可设为false查看过程）
	url := launcher.New().
		Headless(false). // 先设为false调试，确认能抓取到后再改回true
		Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36").
		MustLaunch()

	browser := rod.New().ControlURL(url).MustConnect()
	defer browser.MustClose()

	// 访问1688页面（移除URL中的空格）
	page := browser.MustPage(address)

	// 等待页面基本加载完成
	page.MustWaitLoad()

	// 关键：等待特定元素出现（修正选择器并增加等待时间）
	err := page.Timeout(10 * time.Second).MustElement(selector).WaitVisible()
	if err != nil {
		fmt.Println("等待元素超时:", err)
		return
	}

	// 简短暂停，确保所有图片加载完成
	time.Sleep(2 * time.Second)

	// 获取所有匹配的元素（修正CSS选择器）
	elements := page.MustElements(selector)

	fmt.Printf("找到 %d 个商品图片:\n", len(elements))

	// 遍历并提取src属性
	for i, el := range elements {
		// 确保元素可见
		if el.MustVisible() {
			src, err := el.Attribute("src")
			if err == nil && src != nil {
				fmt.Printf("%d. %s\n", i+1, *src)
			}
		}
	}
}
