export interface Usuario {
  id_usuario: number;
  id_sucursal: number;
  username: string;
  password_hash?: string;
  nombre: string;
  rol?: 'ADMIN' | 'VENDEDOR' | 'CAJERO';
  activo?: boolean;
  created_at?: Date;
}
