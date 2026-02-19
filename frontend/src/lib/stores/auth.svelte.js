// Simple reactive store for Svelte 5
// Using module-level state with $state rune pattern

let _user = $state(null);
let _permissions = $state([]);
let _isAuthenticated = $state(false);
let _isLoading = $state(true);

export const authStore = {
    get user() { return _user; },
    get permissions() { return _permissions; },
    get isAuthenticated() { return _isAuthenticated; },
    get isLoading() { return _isLoading; },

    setUser(user, permissions = []) {
        _user = user;
        _permissions = permissions;
        _isAuthenticated = !!user;
        _isLoading = false;
    },

    clear() {
        _user = null;
        _permissions = [];
        _isAuthenticated = false;
        _isLoading = false;
    },

    setLoading(v) {
        _isLoading = v;
    },

    hasPermission(code, branchId = null) {
        if (!_user) return false;
        if (_user.is_owner) return true;
        return _permissions.some(p => {
            if (p.permission_code !== code) return false;
            if (branchId && p.branch_id && p.branch_id !== branchId) return false;
            return true;
        });
    }
};
