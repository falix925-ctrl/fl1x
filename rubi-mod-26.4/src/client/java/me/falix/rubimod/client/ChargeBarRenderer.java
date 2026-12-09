package me.falix.rubimod.client;

import me.falix.rubimod.item.charge.RubyCharge;
import me.falix.rubimod.item.charge.RubyChargeable;
import net.fabricmc.fabric.api.client.rendering.v1.ExtractItemDecorationsCallback;
import net.minecraft.client.Minecraft;
import net.minecraft.client.gui.Font;
import net.minecraft.client.gui.GuiGraphicsExtractor;
import net.minecraft.client.multiplayer.ClientLevel;
import net.minecraft.util.Mth;
import net.minecraft.world.item.ItemStack;

/**
 * Draws a thin ruby-coloured charge bar along the top of a Ruby tool's icon
 * (hotbar, inventory, containers). The vanilla durability bar stays at the
 * bottom. A full tool's bar pulses.
 */
public final class ChargeBarRenderer {

    private static final int BAR_COLOR = 0xFFE0123D;
    private static final int FULL_COLOR_DIM = 0xFFE0123D;
    private static final int FULL_COLOR_BRIGHT = 0xFFFF8FA6;

    private ChargeBarRenderer() {}

    public static void register() {
        ExtractItemDecorationsCallback.EVENT.register(ChargeBarRenderer::render);
    }

    private static void render(GuiGraphicsExtractor graphics, Font font, ItemStack stack, int x, int y) {
        if (stack.isEmpty() || !(stack.getItem() instanceof RubyChargeable)) {
            return;
        }
        ClientLevel level = Minecraft.getInstance().level;
        if (level == null) {
            return;
        }
        int charge = RubyCharge.get(stack, level);
        if (charge <= 0) {
            return;
        }
        int width = Math.max(1, Math.round(13f * charge / RubyCharge.CAPACITY));
        int color = BAR_COLOR;
        if (charge >= RubyCharge.CAPACITY) {
            float t = (Mth.sin((level.getGameTime() % 40) / 40f * Mth.TWO_PI) + 1f) / 2f;
            color = lerpColor(FULL_COLOR_DIM, FULL_COLOR_BRIGHT, t);
        }

        graphics.fill(x + 2, y + 1, x + 15, y + 3, 0xFF000000);
        graphics.fill(x + 2, y + 1, x + 2 + width, y + 2, color);
    }

    private static int lerpColor(int a, int b, float t) {
        int r = (int) Mth.lerp(t, (a >> 16) & 0xFF, (b >> 16) & 0xFF);
        int g = (int) Mth.lerp(t, (a >> 8) & 0xFF, (b >> 8) & 0xFF);
        int bl = (int) Mth.lerp(t, a & 0xFF, b & 0xFF);
        return 0xFF000000 | (r << 16) | (g << 8) | bl;
    }
}
