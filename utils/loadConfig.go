package utils

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"

	"gopkg.in/ini.v1"
)

func validEmail(email string) bool {
	emailRegex := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	re := regexp.MustCompile(emailRegex)
	return re.MatchString(email)
}

func LoadMailConfig(configPath string) MailMsg {
	cfg, err := ini.Load(configPath)
	if err != nil {
		fmt.Println(err)
	}
	databaseSection := cfg.Section("mail")
	host := databaseSection.Key("host").String()
	username := databaseSection.Key("username").String()
	password := databaseSection.Key("password").String()
	var mailMsg MailMsg
	mailMsg.Password = password
	mailMsg.UserName = username
	mailMsg.Host = host
	return mailMsg
}

func LoadCommandLineMailConfig() {
	srcMail := flag.String("sm", "", "发送邮件的邮箱")
	dstMail := flag.String("dm", "", "接收邮件的邮箱列表，多个邮箱地址使用英文,分隔")
	context := flag.String("context", "", "请输入邮件内容")
	flag.Parse()
	var mailList []string
	dmStr := *dstMail
	if strings.Contains(dmStr, ",") {
		mailList = strings.Split(*dstMail, ",")
	}
	var maiListRegular []string
	var maiListUnregulate []string
	for _, mail := range mailList {
		if validEmail(mail) {
			maiListRegular = append(maiListRegular, mail)
		} else {
			maiListUnregulate = append(maiListUnregulate, mail)
		}
	}
	if len(maiListUnregulate) > 0 {
		fmt.Printf("收件邮箱:%s不合法\n", strings.Join(maiListUnregulate, ","))
		reader := bufio.NewReader(os.Stdin)
		fmt.Printf("是否忽略不合法的邮箱继续执行邮件发送操作?(Y/y/YES/yes/N/n/NO/no)")
		input, _ := reader.ReadString('\n')
		input = strings.ToLower(input)
		input = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(input, "\n"), "\r"), "\n")
		bool := input == "no" || input == "NO" || input == "n" || input == "N"
		fmt.Printf("接收到的命令行输入是: %v\n", bool)
		if input == "no" || input == "n" {
			fmt.Println("你已取消邮件发送，请确认输入的邮件地址之后重新执行脚本")
			os.Exit(1)
		} else {
			fmt.Println("执行")
		}
	}
	fmt.Println(*srcMail, maiListRegular, *context)
}

func GetKubeConfigFile(mainConfigPath string) string {
	cfg, err := ini.Load(mainConfigPath)
	if err != nil {
		fmt.Println(err)
	}
	databaseSection := cfg.Section("k8s")
	kubeconfig := databaseSection.Key("configFile").String()
	return kubeconfig
}
