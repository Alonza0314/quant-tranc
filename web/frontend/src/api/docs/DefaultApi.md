# DefaultApi

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addHolding**](#addholding) | **POST** /api/holdings | Record a holding|
|[**deleteHolding**](#deleteholding) | **DELETE** /api/holdings/{id} | Remove a holding|
|[**getHistoryStatus**](#gethistorystatus) | **GET** /api/history/status | Market history status|
|[**getHoldings**](#getholdings) | **GET** /api/holdings | Holdings|
|[**getMarketOverview**](#getmarketoverview) | **GET** /api/market/overview | Taiwan market snapshot|
|[**getQuotes**](#getquotes) | **GET** /api/quotes | Latest TWSE quotes|
|[**getRecommendations**](#getrecommendations) | **GET** /api/recommendations | Recommendations for the next session|
|[**getSettings**](#getsettings) | **GET** /api/settings | Capital and applied strategies|
|[**getSignalDetail**](#getsignaldetail) | **GET** /api/recommendations/{strategyId}/{code} | Why a stock is (or is not) a signal of a strategy|
|[**getStockDetail**](#getstockdetail) | **GET** /api/stocks/{code} | Stock detail|
|[**getStockIntraday**](#getstockintraday) | **GET** /api/stocks/{code}/intraday | Stock intraday series|
|[**getStrategies**](#getstrategies) | **GET** /api/strategies | Strategy library|
|[**login**](#login) | **POST** /api/login | Login|
|[**logout**](#logout) | **POST** /api/logout | Logout|
|[**putSettings**](#putsettings) | **PUT** /api/settings | Save capital and applied strategies|
|[**simulateStrategy**](#simulatestrategy) | **POST** /api/strategies/{id}/simulate | Simulate a strategy|

# **addHolding**
> Holding addHolding(holdingRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    HoldingRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let holdingRequest: HoldingRequest; //

const { status, data } = await apiInstance.addHolding(
    holdingRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **holdingRequest** | **HoldingRequest**|  | |


### Return type

**Holding**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Invalid holding |  -  |
|**401** | Missing or invalid JWT |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **deleteHolding**
> deleteHolding()

After selling it.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let id: string; // (default to undefined)

const { status, data } = await apiInstance.deleteHolding(
    id
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **id** | [**string**] |  | defaults to undefined|


### Return type

void (empty response body)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | Removed |  -  |
|**401** | Missing or invalid JWT |  -  |
|**404** | No such holding |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getHistoryStatus**
> HistoryStatus getHistoryStatus()

How much daily history is stored and whether the background download is running.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getHistoryStatus();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**HistoryStatus**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Missing or invalid JWT |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getHoldings**
> HoldingsResponse getHoldings()

Positions the user bought by hand, each tied to a strategy.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getHoldings();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**HoldingsResponse**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Missing or invalid JWT |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getMarketOverview**
> MarketOverviewResponse getMarketOverview()

TAIEX (加權指數), the OTC index (櫃買指數), two sector indexes and the near-month TAIEX future, with today\'s one-minute series for the two main indexes. Cached by the backend for a few seconds. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getMarketOverview();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**MarketOverviewResponse**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Missing or invalid JWT |  -  |
|**502** | TWSE could not be reached |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getQuotes**
> QuotesResponse getQuotes()

Near-real-time quotes from the TWSE market information system for listed (上市) and OTC (上櫃) stocks and ETFs, cached by the backend for a few seconds. Outside trading hours the last session\'s figures are returned. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let codes: string; //Comma-separated stock codes, at most 50 (default to undefined)

const { status, data } = await apiInstance.getQuotes(
    codes
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **codes** | [**string**] | Comma-separated stock codes, at most 50 | defaults to undefined|


### Return type

**QuotesResponse**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Invalid or missing stock codes |  -  |
|**401** | Missing or invalid JWT |  -  |
|**502** | TWSE could not be reached |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getRecommendations**
> RecommendationsResponse getRecommendations()

Scans the whole market at the latest close. Lists what each applied strategy buys at the next open, and whether each holding should be sold under its own strategy.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getRecommendations();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**RecommendationsResponse**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Missing or invalid JWT |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getSettings**
> Settings getSettings()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getSettings();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**Settings**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Missing or invalid JWT |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getSignalDetail**
> SignalDetail getSignalDetail()

Explains one stock under one strategy at the latest close: today\'s status, reason, exit plan, a price chart and the strategy\'s past trades in this stock. Uses the applied plan\'s params, else the strategy\'s defaults.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let strategyId: string; // (default to undefined)
let code: string; // (default to undefined)

const { status, data } = await apiInstance.getSignalDetail(
    strategyId,
    code
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **strategyId** | [**string**] |  | defaults to undefined|
| **code** | [**string**] |  | defaults to undefined|


### Return type

**SignalDetail**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Malformed stock code |  -  |
|**401** | Missing or invalid JWT |  -  |
|**404** | Unknown strategy or stock |  -  |
|**409** | The history is still downloading |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getStockDetail**
> StockDetailResponse getStockDetail()

About four months of daily bars (TWSE for listed, TPEx for OTC), the exchange\'s P/E, dividend yield and P/B, and company facts. Cached for 30 minutes. Use /api/quotes for the live price. 

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let code: string; //Stock code such as 2330 or 00631L (default to undefined)

const { status, data } = await apiInstance.getStockDetail(
    code
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **code** | [**string**] | Stock code such as 2330 or 00631L | defaults to undefined|


### Return type

**StockDetailResponse**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Invalid stock code |  -  |
|**401** | Missing or invalid JWT |  -  |
|**404** | No such stock |  -  |
|**502** | The exchange could not be reached |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getStockIntraday**
> StockIntradayResponse getStockIntraday()

One-minute closes of the latest session (from Yahoo Finance), cached for 30 seconds.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let code: string; //Stock code such as 2330 or 00631L (default to undefined)

const { status, data } = await apiInstance.getStockIntraday(
    code
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **code** | [**string**] | Stock code such as 2330 or 00631L | defaults to undefined|


### Return type

**StockIntradayResponse**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Invalid stock code |  -  |
|**401** | Missing or invalid JWT |  -  |
|**404** | No such stock |  -  |
|**502** | A data source could not be reached |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getStrategies**
> StrategiesResponse getStrategies()

Every strategy with its rules, sources and tunable parameters.

### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.getStrategies();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**StrategiesResponse**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**401** | Missing or invalid JWT |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **login**
> LoginResponse login(loginRequest)


### Example

```typescript
import {
    DefaultApi,
    Configuration,
    LoginRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let loginRequest: LoginRequest; //

const { status, data } = await apiInstance.login(
    loginRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **loginRequest** | **LoginRequest**|  | |


### Return type

**LoginResponse**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **logout**
> logout()


### Example

```typescript
import {
    DefaultApi,
    Configuration
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

const { status, data } = await apiInstance.logout();
```

### Parameters
This endpoint does not have any parameters.


### Return type

void (empty response body)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: Not defined


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**204** | No Content |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **putSettings**
> Settings putSettings(settings)

Allocations must add up to at most 100%.

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    Settings
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let settings: Settings; //

const { status, data } = await apiInstance.putSettings(
    settings
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **settings** | **Settings**|  | |


### Return type

**Settings**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Invalid settings |  -  |
|**401** | Missing or invalid JWT |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **simulateStrategy**
> SimulateResponse simulateStrategy(simulateRequest)

Backtests the strategy over the stored history. Signals at each close, fills at the next open, Taiwan fees and tax included, compared with buying 0050.

### Example

```typescript
import {
    DefaultApi,
    Configuration,
    SimulateRequest
} from './api';

const configuration = new Configuration();
const apiInstance = new DefaultApi(configuration);

let id: string; // (default to undefined)
let simulateRequest: SimulateRequest; //

const { status, data } = await apiInstance.simulateStrategy(
    id,
    simulateRequest
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **simulateRequest** | **SimulateRequest**|  | |
| **id** | [**string**] |  | defaults to undefined|


### Return type

**SimulateResponse**

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Invalid parameters |  -  |
|**401** | Missing or invalid JWT |  -  |
|**404** | No such strategy |  -  |
|**409** | Not enough history yet |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

