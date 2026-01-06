export interface LoginRequest {
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  usuario: UsuarioInfo;
  message: string;
  expires_at: number;
}

export interface UsuarioInfo {
  id_usuario: number;
  username: string;
  nombre: string;
  rol: 'ADMIN' | 'VENDEDOR' | 'CAJERO';
  id_sucursal: number;
}
