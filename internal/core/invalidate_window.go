package core

// These helpers take any InvalidationWindow, so the package does not import MyGo; nativeui wraps them for *mygo.Window.

// InvalidateProjection requests frames only when an owned projection changes, without cloning the entire source. The projector and callbacks follow SubscribeProjection's ownership rules. The window owns the subscription lifetime.
func InvalidateProjection[T, V any](source Reader[T], window InvalidationWindow, project func(T) V) func() {
	return InvalidateProjectionWith(source, window, project, SelectorOptions[V]{})
}

// InvalidateProjectionWith is InvalidateProjection with custom equality and optional immediate invalidation from options. Nil inputs and destroyed windows subscribe to nothing. As with Invalidate, the subscription stops when the window closes, the returned function is idempotent, and stopping does not wait for callbacks already running.
func InvalidateProjectionWith[T, V any](source Reader[T], window InvalidationWindow, project func(T) V, options SelectorOptions[V]) func() {
	store := sourceStore(source)
	if store == nil || !validInvalidationTarget(window) || project == nil {
		return func() {}
	}
	return bindInvalidation(window, func(redraw func()) func() {
		return SubscribeProjectionWith(store, project, func(_, _ V) { redraw() }, options)
	})
}

// Invalidate requests a new frame of window's native Content whenever store publishes a snapshot. The subscription stops when the window closes; the returned function stops it earlier and is safe to call repeatedly. Nil inputs and destroyed windows subscribe to nothing. A callback already running when stopped may still request a frame.
func Invalidate[T any](source Observable[T], window InvalidationWindow) (stop func()) {
	if !validObservable(source) || !validInvalidationTarget(window) {
		return func() {}
	}
	return bindInvalidation(window, func(redraw func()) func() {
		return subscribeChangeSignal(source, redraw)
	})
}

// InvalidateSelector requests a frame only when the selected value changes, using SubscribeSelector's equality rules. The subscription stops when the window closes or the returned function is called. Selectors run on writer goroutines and must be concurrency-safe; selected reference values follow the store's ownership policy.
func InvalidateSelector[T any, V any](source Observable[T], window InvalidationWindow, selector func(T) V) (stop func()) {
	return InvalidateSelectorWith(source, window, selector, SelectorOptions[V]{})
}

// InvalidateSelectorWith is InvalidateSelector with custom equality and optional immediate invalidation. Nil inputs and destroyed windows subscribe to nothing. As with Invalidate, stopping does not wait for callbacks already running.
func InvalidateSelectorWith[T any, V any](source Observable[T], window InvalidationWindow, selector func(T) V, options SelectorOptions[V]) (stop func()) {
	if !validObservable(source) || !validInvalidationTarget(window) || selector == nil {
		return func() {}
	}
	return bindInvalidation(window, func(redraw func()) func() {
		return SubscribeSelectorWith(source, selector, func(_, _ V) { redraw() }, options)
	})
}
