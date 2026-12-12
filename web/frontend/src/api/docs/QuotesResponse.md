# QuotesResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**quotes** | [**Array&lt;Quote&gt;**](Quote.md) |  | [default to undefined]
**notFound** | **Array&lt;string&gt;** | Requested codes the exchange does not know | [default to undefined]
**marketOpen** | **boolean** | Whether the regular session (09:00-13:30 Taipei, weekdays) is running | [default to undefined]
**refreshSeconds** | **number** | Suggested polling interval | [default to undefined]
**fetchedAt** | **string** |  | [default to undefined]

## Example

```typescript
import { QuotesResponse } from './api';

const instance: QuotesResponse = {
    quotes,
    notFound,
    marketOpen,
    refreshSeconds,
    fetchedAt,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
