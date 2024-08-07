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
	msg.Topic = "community_device_change1"
	externalJSON := "{\"bizCode\":\"deleteDevice\",\"data\":{\"bizCode\":\"deleteDevice\",\"communityDeviceId\":\"1266451241103265792\",\"devId\":\"1263091447981146112\",\"deviceType\":1,\"oldDevId\":\"\",\"online\":true,\"pid\":\"5guzuovevxnu83sa\",\"projectId\":\"397406318190661989\",\"spaceId\":\"1816291698519584809\"},\"messageId\":\"1267781033262059520\",\"t\":1722304152562}"

	msg.Value = sarama.StringEncoder(externalJSON)

	//msg.Value = sarama.StringEncoder("{\"bizCode\":\"homeOwnerTransfer\",\"bizData\":{\"newOwnerUid\":\"38015480929411072\",\"oldOwnerUid\":\"365924984302178304\"},\"ownerId\":\"10783\",\"uid\":\"365924984302178304\"}")
	// 连接kafka
	//client, err := sarama.NewSyncProducer([]string{"10.6.101.102:9092"}, config)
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
