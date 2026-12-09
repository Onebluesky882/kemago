import * as auth from "./auth";
import * as otp from "./email-otps";

export const { user, session, account, verification ,jwks} = auth;

export const { emailOtps } = otp;

export const schema = {
	user,
	session,
	account,
	verification,
	emailOtps,
	jwks
};
