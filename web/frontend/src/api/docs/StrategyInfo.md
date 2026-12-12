# StrategyInfo


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** |  | [default to undefined]
**name** | **string** |  | [default to undefined]
**category** | **string** |  | [default to undefined]
**summary** | **string** |  | [default to undefined]
**fits** | **string** |  | [default to undefined]
**risks** | **string** |  | [default to undefined]
**sources** | [**Array&lt;StrategySource&gt;**](StrategySource.md) |  | [default to undefined]
**params** | [**Array&lt;StrategyParam&gt;**](StrategyParam.md) |  | [default to undefined]
**rules** | **Array&lt;string&gt;** | Rules at the default parameters | [default to undefined]

## Example

```typescript
import { StrategyInfo } from './api';

const instance: StrategyInfo = {
    id,
    name,
    category,
    summary,
    fits,
    risks,
    sources,
    params,
    rules,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
