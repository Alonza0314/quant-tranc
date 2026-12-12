# MarketOverviewResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**indexes** | [**Array&lt;MarketIndex&gt;**](MarketIndex.md) |  | [default to undefined]
**futures** | [**MarketIndex**](MarketIndex.md) | Near-month TAIEX future, null when TAIFEX data is unavailable | [default to undefined]
**marketOpen** | **boolean** |  | [default to undefined]
**refreshSeconds** | **number** |  | [default to undefined]
**fetchedAt** | **string** |  | [default to undefined]

## Example

```typescript
import { MarketOverviewResponse } from './api';

const instance: MarketOverviewResponse = {
    indexes,
    futures,
    marketOpen,
    refreshSeconds,
    fetchedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
