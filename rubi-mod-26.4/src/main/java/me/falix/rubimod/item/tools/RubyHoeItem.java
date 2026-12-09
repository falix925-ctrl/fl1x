package me.falix.rubimod.item.tools;

import me.falix.rubimod.item.charge.RubyCharge;
import net.minecraft.core.BlockPos;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.world.InteractionResult;
import net.minecraft.world.item.Item;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.item.context.UseOnContext;
import net.minecraft.world.level.Level;
import net.minecraft.world.phys.BlockHitResult;
import net.minecraft.world.phys.Vec3;

/**
 * Charged ability (automatic): tilling a block also tills the 8 blocks around
 * it at the same height, using normal hoe rules for each (the hoe's block
 * transformer, from its item properties).
 */
public class RubyHoeItem extends RubyToolItem {

    public RubyHoeItem(Item.Properties properties) {
        super(properties);
    }

    @Override
    public InteractionResult useOn(UseOnContext context) {
        InteractionResult result = super.useOn(context);
        Level level = context.getLevel();
        if (!result.consumesAction() || level.isClientSide()
                || !(context.getPlayer() instanceof ServerPlayer player) || player.isShiftKeyDown()) {
            return result;
        }

        ItemStack stack = context.getItemInHand();
        BlockPos center = context.getClickedPos();
        for (int dx = -1; dx <= 1; dx++) {
            for (int dz = -1; dz <= 1; dz++) {
                if ((dx == 0 && dz == 0) || stack.isEmpty()
                        || RubyCharge.get(stack, level) < RubyAbilities.AREA_COST_PER_BLOCK) {
                    continue;
                }
                BlockPos target = center.offset(dx, 0, dz);
                BlockHitResult hit = new BlockHitResult(Vec3.atCenterOf(target), context.getClickedFace(), target, false);
                if (super.useOn(new UseOnContext(player, context.getHand(), hit)).consumesAction()) {
                    RubyCharge.trySpend(stack, level, RubyAbilities.AREA_COST_PER_BLOCK);
                }
            }
        }
        return result;
    }
}
