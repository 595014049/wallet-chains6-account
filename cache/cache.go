package cache

import (
	"errors"

	lru "github.com/hashicorp/golang-lru"

	"github.com/dapplink-baas/wallet-chain-account/services/http/models"
)

const ListSize = 1200000

type LruCache struct {
	lruStakingRecords *lru.Cache
	lruBridgeRecords  *lru.Cache
}

func NewLruCache() *LruCache {
	lruStakingRecords, err := lru.New(ListSize)
	if err != nil {
		panic(errors.New("Failed to init lruStakingRecord, err :" + err.Error()))
	}
	lruBridgeRecords, err := lru.New(ListSize)
	if err != nil {
		panic(errors.New("Failed to init lruBridgeRecord, err :" + err.Error()))
	}
	return &LruCache{
		lruStakingRecords: lruStakingRecords,
		lruBridgeRecords:  lruBridgeRecords,
	}
}

func (lc *LruCache) GetStakingRecords(key string) (*models.StakingResponse, error) {
	result, ok := lc.lruStakingRecords.Get(key)
	if !ok {
		return nil, errors.New("lru get Staking records fail")
	}
	return result.(*models.StakingResponse), nil
}
