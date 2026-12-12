# SignalDetail


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**date** | **string** |  | [default to undefined]
**code** | **string** |  | [default to undefined]
**name** | **string** |  | [default to undefined]
**market** | **string** |  | [default to undefined]
**close** | **number** |  | [default to undefined]
**strategyId** | **string** |  | [default to undefined]
**strategyName** | **string** |  | [default to undefined]
**status** | **string** |  | [default to undefined]
**reason** | **string** |  | [default to undefined]
**metrics** | [**Array&lt;Metric&gt;**](Metric.md) |  | [default to undefined]
**rank** | **number** |  | [default to undefined]
**matches** | **number** |  | [default to undefined]
**idleReason** | **string** |  | [default to undefined]
**planApplied** | **boolean** |  | [default to undefined]
**params** | **{ [key: string]: number; }** |  | [default to undefined]
**rules** | **Array&lt;string&gt;** |  | [default to undefined]
**exitPlan** | **Array&lt;string&gt;** |  | [default to undefined]
**levels** | [**Array&lt;SignalLevel&gt;**](SignalLevel.md) |  | [default to undefined]
**order** | [**SignalOrder**](SignalOrder.md) |  | [default to undefined]
**holding** | [**HoldingRecommendation**](HoldingRecommendation.md) |  | [default to undefined]
**chart** | [**Array&lt;SignalPoint&gt;**](SignalPoint.md) |  | [default to undefined]
**past** | [**SignalPast**](SignalPast.md) |  | [default to undefined]

## Example

```typescript
import { SignalDetail } from './api';

const instance: SignalDetail = {
    date,
    code,
    name,
    market,
    close,
    strategyId,
    strategyName,
    status,
    reason,
    metrics,
    rank,
    matches,
    idleReason,
    planApplied,
    params,
    rules,
    exitPlan,
    levels,
    order,
    holding,
    chart,
    past,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
