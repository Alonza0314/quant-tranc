# SimTrade


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **string** |  | [default to undefined]
**name** | **string** |  | [default to undefined]
**entryDate** | **string** |  | [default to undefined]
**entryPrice** | **number** |  | [default to undefined]
**exitDate** | **string** | Empty while still held at the end | [default to undefined]
**exitPrice** | **number** |  | [default to undefined]
**shares** | **number** |  | [default to undefined]
**_return** | **number** | After costs, dividends included | [default to undefined]
**holdDays** | **number** |  | [default to undefined]
**entryReason** | **string** |  | [default to undefined]
**exitReason** | **string** |  | [default to undefined]

## Example

```typescript
import { SimTrade } from './api';

const instance: SimTrade = {
    code,
    name,
    entryDate,
    entryPrice,
    exitDate,
    exitPrice,
    shares,
    _return,
    holdDays,
    entryReason,
    exitReason,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
