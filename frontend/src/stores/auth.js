import { defineStore } from "pinia";
import { api } from "./api";
import { config } from "@/config";
import { throwIfNotOk } from "@/services/errorParser";

export const useAuthStore = defineStore("auth", {
  state: () => ({
    token: localStorage.getItem("access_token") || null,
    expiry: localStorage.getItem("access_token_expiry") || null, // строка ISO

    refreshToken: localStorage.getItem("refresh_token") || null,
    refreshExpiry: localStorage.getItem("refresh_token_expiry") || null,
    /** Email for POST /v1/tokens/refresh (kept in sync with login and /v1/users/me). */
    authEmail: localStorage.getItem("auth_email") || null,
    // данные, которые приходят при регистрации
    activationToken: localStorage.getItem("activation_token") || null,
    activationUserId: localStorage.getItem("activation_user_id") || null,

    user: null,
  }),

  getters: {
    isAuthenticated: (state) => Boolean(state.token),

    /** True when `/v1/users/me` (or equivalent) marks the user as admin — adjust fields to match your API. */
    isAdmin: (state) => {
      const u = state.user
      if (!u || typeof u !== "object") return false
      if (u.is_admin === true) return true
      const r = u.role
      if (typeof r === "string" && r.toLowerCase() === "admin") return true
      return false
    },
  },

  actions: {
    setAuth(token, expiry, refreshToken, refreshExpiry) {
      this.token = token || null;
      this.expiry = expiry || null;
      this.refreshToken = refreshToken || null;
      this.refreshExpiry = refreshExpiry || null;

      if (this.token) localStorage.setItem("access_token", this.token);
      else localStorage.removeItem("access_token");

      if (this.expiry) localStorage.setItem("access_token_expiry", this.expiry);
      else localStorage.removeItem("access_token_expiry");

      if (this.refreshToken) localStorage.setItem("refresh_token", this.refreshToken);
      else localStorage.removeItem("refresh_token");

      if (this.refreshExpiry) localStorage.setItem("refresh_token_expiry", this.refreshExpiry);
      else localStorage.removeItem("refresh_token_expiry");
    },

    setActivation(activationToken, userId) {
      this.activationToken = activationToken || null;
      this.activationUserId = userId != null ? String(userId) : null;

      if (this.activationToken) localStorage.setItem("activation_token", this.activationToken);
      else localStorage.removeItem("activation_token");

      if (this.activationUserId) localStorage.setItem("activation_user_id", this.activationUserId);
      else localStorage.removeItem("activation_user_id");
    },

    setUser(user) {
      this.user = user
    },

    setAccessToken(token, expiry) {
      this.token = token
      this.expiry = expiry

      if (this.token) localStorage.setItem("access_token", this.token);
      else localStorage.removeItem("access_token");

      if (this.expiry) localStorage.setItem("access_token_expiry", this.expiry);
      else localStorage.removeItem("access_token_expiry");
    },

    setAuthEmail(email) {
      const e = email != null && String(email).trim() ? String(email).trim() : null
      this.authEmail = e
      if (e) localStorage.setItem("auth_email", e)
      else localStorage.removeItem("auth_email")
    },

    async fetchMe() {
      if (!this.token) { this.user = null; return null; }
      try {
        const me = await api.get("/v1/users/me");
        const u = me.user ?? me
        this.user = u
        if (u?.email) this.setAuthEmail(u.email)
      } catch {
        this.logout()
      }
    },

    async login(email, password) {
      const data = await api.post("/v1/tokens/authentication", { email, password })
      const token = data?.access_token?.token ?? null;
      const expiry = data?.access_token?.expiry ?? data?.access_token?.expity ?? null;
      const refreshToken = data?.refresh_token?.token ?? null;
      const refreshExpiry = data?.refresh_token?.expiry ?? data?.refresh_token?.expity ?? null;

      if (!token || !refreshToken) throw new Error("Login failed: token missing in response");

      this.setAuth(token, expiry, refreshToken, refreshExpiry);
      this.setAuthEmail(email);
      this.setActivation(null, null);
      this.user = null;
      return data;
    },

    async register(username, email, password) {
      const data = await api.post("/v1/users", { username, email, password });

      const activationToken = data?.activation_token?.token ?? data?.activation_token ?? null;
      const userId = data?.user?.id ?? data?.id ?? null;
      if (activationToken) {
        this.setActivation(activationToken, userId);
      }

      const accessToken =
        data?.access_token?.token ?? data?.authentication_token?.token ?? null;
      const accessExpiry =
        data?.access_token?.expiry ??
        data?.access_token?.expity ??
        data?.authentication_token?.expiry ??
        data?.authentication_token?.expity ??
        null;
      const refreshToken = data?.refresh_token?.token ?? null;
      const refreshExpiry =
        data?.refresh_token?.expiry ?? data?.refresh_token?.expity ?? null;

      if (accessToken && refreshToken) {
        this.setAuth(accessToken, accessExpiry, refreshToken, refreshExpiry);
        this.setAuthEmail(email);
        if (!activationToken) this.setActivation(null, null);
        this.user = data?.user ?? null;
        return data;
      }

      await this.login(email, password);
      return data;
    },

    /** PUT /v1/users/activated — confirm email from activation link (no session required). */
    async activateAccount(activationToken) {
      const token = activationToken != null ? String(activationToken).trim() : "";
      if (!token) throw new Error("Activation token is missing");

      const res = await fetch(`${config.apiUrl}/v1/users/activated`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ token }),
      });
      await throwIfNotOk(res);
      const data = res.status === 204 ? null : await res.json().catch(() => null);

      this.setActivation(null, null);
      if (this.token) await this.fetchMe();
      return data;
    },

    /** POST /v1/tokens/activation — resend activation email. */
    async resendActivationEmail(email) {
      const e = email != null ? String(email).trim() : "";
      if (!e) throw new Error("Email is missing");
      return api.post("/v1/tokens/activation", { email: e });
    },

    logout() {
      this.setAuthEmail(null);
      this.setAuth(null, null, null, null);
      this.setActivation(null, null);
      this.user = null;
    },
  },
});
