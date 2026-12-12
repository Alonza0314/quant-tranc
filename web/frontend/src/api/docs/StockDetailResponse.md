# StockDetailResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **string** |  | [default to undefined]
**name** | **string** |  | [default to undefined]
**market** | **string** |  | [default to undefined]
**industry** | **string** | Industry name, empty for ETFs | [default to undefined]
**daily** | [**Array&lt;DailyBar&gt;**](DailyBar.md) |  | [default to undefined]
**valuation** | [**Valuation**](Valuation.md) |  | [default to undefined]
**profile** | [**CompanyProfile**](CompanyProfile.md) | Null for ETFs and other funds | [default to undefined]
**fetchedAt** | **string** |  | [default to undefined]

## Example

```typescript
import { StockDetailResponse } from './api';

const instance: StockDetailResponse = {
    code,
    name,
    market,
    industry,
    daily,
    valuation,
    profile,
    fetchedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
