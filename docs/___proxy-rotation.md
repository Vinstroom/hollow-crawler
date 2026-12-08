# Proxy Rotation Design

Hollow-Crawler employs a sophisticated proxy rotation mechanism to ensure high throughput and politeness while scraping. Here's a brief explanation of the design and key modules involved.

## Design Overview

The proxy rotation system follows a finite state machine (FSM) approach, using the `proxy_rotator_fsm` module. This FSM manages proxy states, including active, inactive, and blacklisted. It triggers events like `proxy.blacklisted`, `proxy.inactive`, and `proxy.activated`, handled by the `proxy_event_emitter` module.

## Key Modules

### `proxy_iterator.go`
- Manages retrieval and iteration of proxies from configured sources.
- Ensures proxy deduplication by integrating with the `deduplicator` module.

### `proxy_rotator.go` & `proxy_rotator_fsm.go`
- Core of the proxy rotation logic.
- `proxy_rotator_fsm` implements the FSM for managing proxy states.

### `proxy_event_emitter.go`
- Emits events related to proxy state changes, consumed by other modules like `proxy_iterator` and `proxy_serializer`.
- Uses the `event_emitter_3` module for efficient events handling.

### `proxy_serializer.go` & `proxy_serializer_2.go`
- Serialize proxy data for storage and deserialization.
- Integrates with the `serialization` module for JSON serialization.

### `proxy_state.go`
- Defines the proxy state structure, used across the proxy rotation modules.

### `deduplication_errors.go`, `deduplication_events.go`, and `deduplicator.go`
- Proxy deduplication is handled by the `deduplicator` module, ensuring unique proxies are used.
- Related errors and events are managed by the `deduplication_errors.go` and `deduplication_events.go` modules, respectively.

This design ensures efficient, polite, and high-throughput proxy rotation, while minimizing duplicate usage and unwanted behaviors.
