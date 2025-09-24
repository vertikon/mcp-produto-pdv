-- Migration: 010_enable_rls_all.sql
-- Description: Enable Row Level Security for all tables

-- Enable RLS on sales table
ALTER TABLE sales ENABLE ROW LEVEL SECURITY;
ALTER TABLE sale_items ENABLE ROW LEVEL SECURITY;

-- Create tenant isolation policies for sales
DO $$
BEGIN
  EXECUTE $q$CREATE POLICY tenant_isolation_sales ON sales
    FOR ALL USING (tenant_id = current_setting('app.tenant_id')::uuid)$q$;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$
BEGIN
  EXECUTE $q$CREATE POLICY tenant_isolation_sale_items ON sale_items
    FOR ALL USING (
      EXISTS (
        SELECT 1 FROM sales 
        WHERE sales.id = sale_items.sale_id 
        AND sales.tenant_id = current_setting('app.tenant_id')::uuid
      )
    )$q$;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

-- Create optimized indexes for tenant filtering
CREATE INDEX IF NOT EXISTS idx_sales_tenant ON sales(tenant_id);
CREATE INDEX IF NOT EXISTS idx_sale_items_tenant_via_sale ON sale_items(sale_id);

-- Function to set tenant context
CREATE OR REPLACE FUNCTION set_tenant_context(tenant_uuid UUID)
RETURNS void AS $$
BEGIN
  PERFORM set_config('app.tenant_id', tenant_uuid::text, true);
END;
$$ LANGUAGE plpgsql;