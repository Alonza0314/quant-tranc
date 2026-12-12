# BuyRecommendation


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**strategyId** | **string** |  | [default to undefined]
**strategyName** | **string** |  | [default to undefined]
**code** | **string** |  | [default to undefined]
**name** | **string** |  | [default to undefined]
**market** | **string** |  | [default to undefined]
**close** | **number** |  | [default to undefined]
**reason** | **string** |  | [default to undefined]
**metrics** | [**Array&lt;Metric&gt;**](Metric.md) |  | [default to undefined]
**shares** | **number** | Suggested shares, 0 when the budget is too small | [default to undefined]
**amount** | **number** |  | [default to undefined]
**rank** | **number** |  | [default to undefined]
**backup** | **boolean** | Beyond the free slots, an alternative | [default to undefined]

## Example

```typescript
import { BuyRecommendation } from './api';

const instance: BuyRecommendation = {
    strategyId,
    strategyName,
    code,
    name,
    market,
    close,
    reason,
    metrics,
    shares,
    amount,
    rank,
    backup,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
