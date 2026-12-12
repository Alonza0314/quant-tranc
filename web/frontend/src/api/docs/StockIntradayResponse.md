# StockIntradayResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **string** |  | [default to undefined]
**date** | **string** |  | [default to undefined]
**prevClose** | **number** |  | [default to undefined]
**series** | [**Array&lt;PricePoint&gt;**](PricePoint.md) |  | [default to undefined]
**marketOpen** | **boolean** |  | [default to undefined]
**refreshSeconds** | **number** |  | [default to undefined]
**fetchedAt** | **string** |  | [default to undefined]

## Example

```typescript
import { StockIntradayResponse } from './api';

const instance: StockIntradayResponse = {
    code,
    date,
    prevClose,
    series,
    marketOpen,
    refreshSeconds,
    fetchedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
