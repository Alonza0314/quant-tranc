# Quote


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **string** |  | [default to undefined]
**name** | **string** |  | [default to undefined]
**market** | **string** | tse for listed, otc for over-the-counter | [default to undefined]
**price** | **number** | Last trade; before any trade, the order book midpoint or the previous close | [default to undefined]
**traded** | **boolean** | False when there has been no trade yet today | [default to undefined]
**prevClose** | **number** |  | [default to undefined]
**open** | **number** |  | [default to undefined]
**high** | **number** |  | [default to undefined]
**low** | **number** |  | [default to undefined]
**change** | **number** |  | [default to undefined]
**changePercent** | **number** |  | [default to undefined]
**volume** | **number** | Board lots (張) traded today | [default to undefined]
**bid** | **number** |  | [default to undefined]
**ask** | **number** |  | [default to undefined]
**bids** | [**Array&lt;OrderLevel&gt;**](OrderLevel.md) | Five best bids, best first | [default to undefined]
**asks** | [**Array&lt;OrderLevel&gt;**](OrderLevel.md) | Five best asks, best first | [default to undefined]
**limitUp** | **number** |  | [default to undefined]
**limitDown** | **number** |  | [default to undefined]
**date** | **string** |  | [default to undefined]
**time** | **string** | Taipei time of the quote, HH:MM:SS | [default to undefined]

## Example

```typescript
import { Quote } from './api';

const instance: Quote = {
    code,
    name,
    market,
    price,
    traded,
    prevClose,
    open,
    high,
    low,
    change,
    changePercent,
    volume,
    bid,
    ask,
    bids,
    asks,
    limitUp,
    limitDown,
    date,
    time,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
