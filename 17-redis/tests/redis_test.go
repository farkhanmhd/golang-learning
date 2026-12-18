package tests

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

var client = redis.NewClient(&redis.Options{
	Addr: "localhost:6379",
	DB:   0,
})

func TestConnection(t *testing.T) {
	assert.NotNil(t, client)
}

var ctx = context.Background()

func TestPing(t *testing.T) {
	result, err := client.Ping(ctx).Result()
	assert.Nil(t, err)
	assert.Equal(t, "PONG", result)
}

func TestString(t *testing.T) {
	client.Set(ctx, "name", "Rick", 3*time.Second)
	result, err := client.Get(ctx, "name").Result()
	assert.Nil(t, err)
	assert.Equal(t, "Rick", result)

	time.Sleep(5 * time.Second)

	result, err = client.Get(ctx, "name").Result()
	assert.NotNil(t, err)
}

func TestList(t *testing.T) {
	client.RPush(ctx, "slogan", "Never")
	client.RPush(ctx, "slogan", "Give")
	client.RPush(ctx, "slogan", "Up")

	assert.Equal(t, "Never", client.LPop(ctx, "slogan").Val())
	assert.Equal(t, "Give", client.LPop(ctx, "slogan").Val())
	assert.Equal(t, "Up", client.LPop(ctx, "slogan").Val())

	client.Del(ctx, "slogan")
}

func TestSet(t *testing.T) {
	client.SAdd(ctx, "students", "Rick")
	client.SAdd(ctx, "students", "Rick")
	client.SAdd(ctx, "students", "Maggie")
	client.SAdd(ctx, "students", "Maggie")
	client.SAdd(ctx, "students", "Glenn")
	client.SAdd(ctx, "students", "Glenn")

	assert.Equal(t, int64(3), client.SCard(ctx, "students").Val())
	assert.Equal(t, []string{"Rick", "Maggie", "Glenn"}, client.SMembers(ctx, "students").Val())
}

func TestSortedSet(t *testing.T) {
	client.ZAdd(ctx, "scores", redis.Z{Score: 100, Member: "Rick"})
	client.ZAdd(ctx, "scores", redis.Z{Score: 85, Member: "Maggie"})
	client.ZAdd(ctx, "scores", redis.Z{Score: 95, Member: "Glenn"})

	assert.Equal(t, []string{"Maggie", "Glenn", "Rick"}, client.ZRange(ctx, "scores", 0, -1).Val())

	assert.Equal(t, "Rick", client.ZPopMax(ctx, "scores").Val()[0].Member)
	assert.Equal(t, "Glenn", client.ZPopMax(ctx, "scores").Val()[0].Member)
	assert.Equal(t, "Maggie", client.ZPopMax(ctx, "scores").Val()[0].Member)
}

func TestHash(t *testing.T) {
	client.HSet(ctx, "user:1", "id", "1")
	client.HSet(ctx, "user:1", "name", "Rick")
	client.HSet(ctx, "user:1", "email", "rick@alexandria.com")

	user := client.HGetAll(ctx, "user:1").Val()
	fmt.Println(user)

	assert.Equal(t, "1", user["id"])
	assert.Equal(t, "Rick", user["name"])
	assert.Equal(t, "rick@alexandria.com", user["email"])

	client.Del(ctx, "user:1")
}

func TestGeoPoint(t *testing.T) {
	client.GeoAdd(ctx, "sellers", &redis.GeoLocation{
		Name:      "Toko A",
		Longitude: 106.818489,
		Latitude:  -6.178966,
	})
	client.GeoAdd(ctx, "sellers", &redis.GeoLocation{
		Name:      "Toko B",
		Longitude: 106.821568,
		Latitude:  -6.180662,
	})

	distance := client.GeoDist(ctx, "sellers", "Toko A", "Toko B", "km").Val()
	assert.Equal(t, 0.3892, distance)

	sellers := client.GeoSearch(ctx, "sellers", &redis.GeoSearchQuery{
		Longitude:  106.819143,
		Latitude:   -6.180182,
		Radius:     5,
		RadiusUnit: "km",
	}).Val()
	assert.Equal(t, []string{"Toko A", "Toko B"}, sellers)
}

func TestHyperLogLog(t *testing.T) {
	client.PFAdd(ctx, "visitors", "Rick", "Hershel", "Glenn")
	client.PFAdd(ctx, "visitors", "Rick", "Daryl", "Maggie")
	client.PFAdd(ctx, "visitors", "Carl", "Hershel", "Glenn")

	total := client.PFCount(ctx, "visitors").Val()
	assert.Equal(t, int64(total), total)
}

func TestPipeline(t *testing.T) {
	_, err := client.Pipelined(ctx, func(pipeliner redis.Pipeliner) error {
		pipeliner.SetEx(ctx, "name", "Rick", 5*time.Second)
		pipeliner.SetEx(ctx, "address", "USA", 5*time.Second)
		return nil
	})
	assert.Nil(t, err)
	assert.Equal(t, "Rick", client.Get(ctx, "name").Val())
	assert.Equal(t, "USA", client.Get(ctx, "address").Val())
}

func TestTransaction(t *testing.T) {
	_, err := client.Pipelined(ctx, func(pipeliner redis.Pipeliner) error {
		pipeliner.SetEx(ctx, "name", "Rick", 5*time.Second)
		pipeliner.SetEx(ctx, "address", "USA", 5*time.Second)
		return nil
	})
	assert.Nil(t, err)
	assert.Equal(t, "Rick", client.Get(ctx, "name").Val())
	assert.Equal(t, "USA", client.Get(ctx, "address").Val())
}

func TestPublishStream(t *testing.T) {
	for range 10 {
		err := client.XAdd(ctx, &redis.XAddArgs{
			Stream: "members",
			Values: map[string]any{
				"name":    "Rick",
				"country": "USA",
			},
		}).Err()
		assert.Nil(t, err)
	}
}

func TestCreateConsumerGroup(t *testing.T) {
	client.XGroupCreate(ctx, "members", "group-1", "0")
	client.XGroupCreateConsumer(ctx, "members", "group-1", "consumer-1")
	client.XGroupCreateConsumer(ctx, "members", "group-1", "consumer-2")
}

func TestConsumeStream(t *testing.T) {
	streams := client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    "group-1",
		Consumer: "consumer-1",
		Streams:  []string{"members", ">"},
		Count:    2,
		Block:    5 * time.Second,
	}).Val()

	for _, stream := range streams {
		for _, message := range stream.Messages {
			fmt.Println(message.ID)
			fmt.Println(message.Values)
		}
	}
}

func TestSubscribePubSub(t *testing.T) {
	subscriber := client.Subscribe(ctx, "channel-1")
	defer subscriber.Close()
	for range 10 {
		message, err := subscriber.ReceiveMessage(ctx)
		assert.Nil(t, err)
		fmt.Println(message.Payload)
	}
}

func TestPublishPubSub(t *testing.T) {
	for i := range 10 {
		err := client.Publish(ctx, "channel-1", "Hello "+strconv.Itoa(i)).Err()
		assert.Nil(t, err)
	}
}
