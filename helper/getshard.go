package helper

import "hash/fnv"

func GetShardIndex(sku string, totalShards int) int {
	hash := fnv.New32a()
	hash.Write([]byte(sku))

	return int(hash.Sum32()) % totalShards
}