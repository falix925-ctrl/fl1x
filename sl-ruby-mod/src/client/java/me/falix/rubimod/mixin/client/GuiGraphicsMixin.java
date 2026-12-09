package me.falix.rubimod.mixin.client;

import me.falix.rubimod.client.ChargeBarRenderer;
import net.minecraft.client.gui.Font;
import net.minecraft.client.gui.GuiGraphics;
import net.minecraft.world.item.ItemStack;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

/** Adds the Ruby charge bar to item slot decorations (next to durability and stack count). */
@Mixin(GuiGraphics.class)
public abstract class GuiGraphicsMixin {

    @Inject(method = "renderItemDecorations(Lnet/minecraft/client/gui/Font;Lnet/minecraft/world/item/ItemStack;IILjava/lang/String;)V",
            at = @At("TAIL"))
    private void rubimod$renderChargeBar(Font font, ItemStack stack, int x, int y, String text, CallbackInfo ci) {
        ChargeBarRenderer.render((GuiGraphics) (Object) this, stack, x, y);
    }
}
