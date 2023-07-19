package main

import (
	"fmt"

	"github.com/Shopify/sarama"
)

func main() {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll          // 发送完数据需要leader和follow都确认
	config.Producer.Partitioner = sarama.NewRandomPartitioner // 新选出一个partition
	config.Producer.Return.Successes = true                   // 成功交付的消息将在success channel返回

	// 构造一个消息
	msg := &sarama.ProducerMessage{}
	msg.Topic = "space_change_message1"
	//msg.Value = sarama.StringEncoder("    {\"authBy\":\"1645395417530675201\",\"cstruId\":\"1678238074002055170\",\"projectId\":\"226556440674833951\",\"spaceIds\":[\"154107613\",\"154108442\",\"154135895\",\"154136596\",\"154302965\",\"154547376\",\"154548042\",\"154633392\",\"154668781\",\"154668905\",\"154670484\",\"154715507\",\"154778568\",\"154778571\"],\"taskId\":\"20230713000010\",\"taskName\":\"主任务测试-yjj-0713-1\",\"tenantId\":\"dcccvmvmrsptq3acr8hs\",\"type\":1}")
	msg.Value = sarama.StringEncoder("{	\"data\": {		\"data\": \"{\"spaceId\":\"159878982\",\"parentSpaceId\":\"159867717\",\"time\":1689231905106,\"spaceName\":\"你在干什么\",\"bizType\":\"add\",\"bizCode\":\"spaceChange\"}\",		\"protocol\": 50101,		\"pv\": \"1.0\",		\"sign\": \"1157513867\",		\"t\": 1689231905107,		\"businessId\": \"dcccvmvmrsptq3acr8hs\"	},	\"count\": 0,	\"ct\": 0,	\"rt\": 0,	\"groupId\": null,	\"offsets\": null}")
	// 连接kafka
	client, err := sarama.NewSyncProducer([]string{"10.202.244.23:31093"}, config)
	if err != nil {
		fmt.Println("producer closed, err:", err)
		return
	}
	defer client.Close()
	// 发送消息
	pid, offset, err := client.SendMessage(msg)
	if err != nil {
		fmt.Println("send msg failed, err:", err)
		return
	}
	fmt.Printf("pid:%v offset:%v\n", pid, offset)
}
