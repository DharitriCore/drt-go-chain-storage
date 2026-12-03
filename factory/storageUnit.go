package factory

import (
	"github.com/DharitriCore/drt-go-chain-storage/common"
	"github.com/DharitriCore/drt-go-chain-storage/storageUnit"
)

// NewStorageUnitFromConf creates a new storage unit from a storage unit config
func NewStorageUnitFromConf(cacheConf common.CacheConfig, dbConf common.DBConfig) (*storageUnit.Unit, error) {
	if dbConf.MaxBatchSize > int(cacheConf.Capacity) {
		return nil, common.ErrCacheSizeIsLowerThanBatchSize
	}

	cache, err := NewCache(cacheConf)
	if err != nil {
		return nil, err
	}

	argDB := ArgDB{
		DBType:                dbConf.Type,
		Path:                  dbConf.FilePath,
		BatchDelaySeconds:     dbConf.BatchDelaySeconds,
		MaxBatchSize:          dbConf.MaxBatchSize,
		MaxOpenFiles:          dbConf.MaxOpenFiles,
		BloomFilterBitsPerKey: dbConf.BloomFilterBitsPerKey,
	}
	db, err := NewDB(argDB)
	if err != nil {
		return nil, err
	}

	return storageUnit.NewStorageUnit(cache, db)
}
