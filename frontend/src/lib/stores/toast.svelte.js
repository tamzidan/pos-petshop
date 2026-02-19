let _toasts = $state([]);
let _nextId = 0;

export const toastStore = {
    get toasts() { return _toasts; },

    add(message, type = 'success', duration = 3000) {
        const id = _nextId++;
        _toasts = [..._toasts, { id, message, type }];
        setTimeout(() => {
            _toasts = _toasts.filter(t => t.id !== id);
        }, duration);
    },

    success(msg) { this.add(msg, 'success'); },
    error(msg) { this.add(msg, 'error', 5000); },
    warning(msg) { this.add(msg, 'warning', 4000); }
};
