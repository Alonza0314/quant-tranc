# MarketIndex


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **string** |  | [default to undefined]
**name** | **string** |  | [default to undefined]
**market** | **string** |  | [default to undefined]
**value** | **number** |  | [default to undefined]
**prevClose** | **number** |  | [default to undefined]
**open** | **number** |  | [default to undefined]
**high** | **number** |  | [default to undefined]
**low** | **number** |  | [default to undefined]
**change** | **number** |  | [default to undefined]
**changePercent** | **number** |  | [default to undefined]
**turnover** | **number** | NT$ traded today; only for the TAIEX and OTC indexes | [default to undefined]
**series** | [**Array&lt;PricePoint&gt;**](PricePoint.md) | One-minute values since the open; empty for sector indexes and futures | [default to undefined]
**date** | **string** |  | [default to undefined]
**time** | **string** |  | [default to undefined]

## Example

```typescript
import { MarketIndex } from './api';

const instance: MarketIndex = {
    code,
    name,
    market,
    value,
    prevClose,
    open,
    high,
    low,
    change,
    changePercent,
    turnover,
    series,
    date,
    time,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
