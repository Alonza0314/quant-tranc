# SimResult


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**startDate** | **string** |  | [default to undefined]
**endDate** | **string** |  | [default to undefined]
**equity** | [**Array&lt;EquityPoint&gt;**](EquityPoint.md) |  | [default to undefined]
**benchmark** | [**Array&lt;EquityPoint&gt;**](EquityPoint.md) |  | [default to undefined]
**metrics** | [**SimMetrics**](SimMetrics.md) |  | [default to undefined]
**trades** | [**Array&lt;SimTrade&gt;**](SimTrade.md) |  | [default to undefined]

## Example

```typescript
import { SimResult } from './api';

const instance: SimResult = {
    startDate,
    endDate,
    equity,
    benchmark,
    metrics,
    trades,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
