`mobile` owns how the client app is assembled at startup: it builds each store and port once, joins features through bridges, and mounts the Providers tree, the frame and the routes.

## Must not

- Hold behavior. Auth, files, events and error reporting live in their owner module, and `mobile` only builds them and passes them in.
- Hold more than the parts `bridges/`, `view/` and `wiring/`, each one folder deep. `bridges/<from>To<to>.ts(x)` is the one place two features meet; a bridge named for one module joins parts of that module that kept their port.
- Be imported by a feature or shared module. Only `app/` and tests reach it.
