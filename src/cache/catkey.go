package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"

	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/catkey"
	"golang.org/x/sync/errgroup"
)

type CatKeyCache struct {
	ckDB         catkey.RepoDB
	mutex        *sync.RWMutex
	contentStore map[string]*catkey.CatKeys
	idStore      map[int]string // this just has the content here
}

// Delete implements [catkey.CatKeyCache].
func (ckC *CatKeyCache) Delete(id int) error {
	ckC.mutex.Lock()
	defer ckC.mutex.Unlock()
	key, exists := ckC.idStore[id]
	if !exists {
		return errors.New("catkey not stored")
	}

	if err := ckC.ckDB.DeleteCatKey(id); err != nil {
		return err
	}

	delete(ckC.idStore, id)
	delete(ckC.contentStore, key)
	return nil
}

func (ckC *CatKeyCache) getByKeyUnlocked(key string) (*catkey.CatKeys, bool) {
	v, exists := ckC.contentStore[key]
	if !exists {
		return nil, false
	}
	out := new(catkey.CatKeys)
	*out = *v
	return out, true
}

// GetByContentAndType implements [catkey.CatKeyCache].
func (ckC *CatKeyCache) GetByContentAndType(content string, isKey bool) (*catkey.CatKeys, bool) {
	ckC.mutex.RLock()
	defer ckC.mutex.RUnlock()
	key := ckC.genKey(content, isKey)
	return ckC.getByKeyUnlocked(key)

}

// GetByID implements [catkey.CatKeyCache].
func (ckC *CatKeyCache) GetByID(id int) (*catkey.CatKeys, bool) {
	ckC.mutex.RLock()
	defer ckC.mutex.RUnlock()
	key, exist := ckC.idStore[id]
	if !exist {
		return nil, exist
	}

	return ckC.getByKeyUnlocked(key)
}

// Set implements [catkey.CatKeyCache].
func (ckC *CatKeyCache) Set(v *catkey.NewCatKey) error {
	ckC.mutex.Lock()
	defer ckC.mutex.Unlock()

	id, err := ckC.ckDB.InsertCatKey(v)
	if err != nil {
		return err

	}
	key := ckC.genKey(v.Content, v.IsKeyword)

	toSave := new(catkey.CatKeys)
	toSave.NewCatKey = *v
	toSave.ID = id

	ckC.contentStore[key] = toSave
	ckC.idStore[id] = key
	return nil
}

func (ckC *CatKeyCache) setWithoutDB(v *catkey.CatKeys) {
	ckC.mutex.Lock()
	defer ckC.mutex.Unlock()
	key := ckC.genKey(v.Content, v.IsKeyword)
	toSave := new(catkey.CatKeys)
	*toSave = *v
	ckC.contentStore[key] = toSave
	ckC.idStore[v.ID] = key
}

func (ckC *CatKeyCache) setUnlocked(v *catkey.CatKeys) {
	key := ckC.genKey(v.Content, v.IsKeyword)
	ckC.idStore[v.ID] = key
	newStoreValue := new(catkey.CatKeys)
	*newStoreValue = *v
	ckC.contentStore[key] = newStoreValue

}

func (ckC *CatKeyCache) SetKeys(isKey bool, values []string) ([]int, error) {
	out := make([]int, len(values))
	var g errgroup.Group
	for i, content := range values {
		g.Go(func() error {

			v, exists := ckC.GetByContentAndType(content, isKey)
			if exists {
				out[i] = v.ID
				return nil
			}

			id, err := ckC.ckDB.InsertCatKey(&catkey.NewCatKey{
				Content:   content,
				IsKeyword: isKey,
			})
			if err != nil {
				return err
			}
			ckC.setWithoutDB(&catkey.CatKeys{
				ID:        id,
				Content:   content,
				IsKeyword: isKey,
			})
			out[i] = id
			return nil
		})

	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}

func NewCatKeyCache(repos *domain.Repositories) (catkey.CatKeyCache, error) {
	out := &CatKeyCache{
		ckDB:         repos.CatKeyDB,
		mutex:        new(sync.RWMutex),
		contentStore: make(map[string]*catkey.CatKeys),
		idStore:      make(map[int]string),
	}
	cks, err := out.ckDB.GetAllCatkeys()
	if err != nil {
		return nil, err
	}
	for _, ck := range cks {
		out.setUnlocked(&ck)
	}

	return out, nil
}

func (ckC *CatKeyCache) genKey(content string, isKey bool) string {
	isKeyword := "false"
	if isKey {
		isKeyword = "true"
	}
	sum := sha256.Sum256([]byte(content + isKeyword))
	return hex.EncodeToString(sum[:])
}
