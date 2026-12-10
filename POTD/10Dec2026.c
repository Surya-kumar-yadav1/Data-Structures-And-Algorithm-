typedef struct {
    int key;
    int val;
    UT_hash_handle hh;
} HashItem;

HashItem* hashFindItem(HashItem** obj, int key) {
    HashItem* pEntry = NULL;
    HASH_FIND_INT(*obj, &key, pEntry);
    return pEntry;
}

bool hashAddItem(HashItem** obj, int key, int val) {
    if (hashFindItem(obj, key)) {
        return false;
    }
    HashItem* pEntry = (HashItem*)malloc(sizeof(HashItem));
    pEntry->key = key;
    pEntry->val = val;
    HASH_ADD_INT(*obj, key, pEntry);
    return true;
}

int hashGetItem(HashItem** obj, int key, int defaultVal) {
    HashItem* pEntry = hashFindItem(obj, key);
    if (!pEntry) {
        return defaultVal;
    }
    return pEntry->val;
}

void hashFree(HashItem** obj) {
    HashItem *curr = NULL, *tmp = NULL;
    HASH_ITER(hh, *obj, curr, tmp) {
        HASH_DEL(*obj, curr);
        free(curr);
    }
}

int* arrayChange(int* nums, int numsSize, int** operations, int operationsSize,
                 int* operationsColSize, int* returnSize) {
    HashItem* pos = NULL;
    for (int i = 0; i < numsSize; i++) {
        hashAddItem(&pos, nums[i], i);
    }

    for (int i = 0; i < operationsSize; i++) {
        int x = operations[i][0], y = operations[i][1];
        int index = hashGetItem(&pos, x, 0);
        HashItem* pEntry = hashFindItem(&pos, x);
        if (pEntry) {
            HASH_DEL(pos, pEntry);
            free(pEntry);
        }

        nums[index] = y;
        hashAddItem(&pos, y, index);
    }

    hashFree(&pos);
    *returnSize = numsSize;
    return nums;
}
