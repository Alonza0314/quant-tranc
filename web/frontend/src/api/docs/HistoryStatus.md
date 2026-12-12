# HistoryStatus


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**syncing** | **boolean** |  | [default to undefined]
**done** | **number** | Dates fetched in the current pass | [default to undefined]
**total** | **number** | Dates the current pass has to fetch | [default to undefined]
**tradingDays** | **number** |  | [default to undefined]
**stocks** | **number** |  | [default to undefined]
**firstDate** | **string** |  | [default to undefined]
**lastDate** | **string** |  | [default to undefined]
**lastError** | **string** |  | [default to undefined]
**lastSyncAt** | **string** | RFC 3339, empty before the first pass | [default to undefined]

## Example

```typescript
import { HistoryStatus } from './api';

const instance: HistoryStatus = {
    syncing,
    done,
    total,
    tradingDays,
    stocks,
    firstDate,
    lastDate,
    lastError,
    lastSyncAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
