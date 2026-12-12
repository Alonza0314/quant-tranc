# Recommendations


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**date** | **string** | The close the signals come from | [default to undefined]
**plans** | [**Array&lt;PlanSummary&gt;**](PlanSummary.md) |  | [default to undefined]
**buys** | [**Array&lt;BuyRecommendation&gt;**](BuyRecommendation.md) |  | [default to undefined]
**holdings** | [**Array&lt;HoldingRecommendation&gt;**](HoldingRecommendation.md) |  | [default to undefined]

## Example

```typescript
import { Recommendations } from './api';

const instance: Recommendations = {
    date,
    plans,
    buys,
    holdings,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
